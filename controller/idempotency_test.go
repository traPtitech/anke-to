package controller

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/guregu/null/v6"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/traPtitech/anke-to/model"
	"github.com/traPtitech/anke-to/openapi"
)

// uniqueUser returns a traQ ID that no other (parallel) test uses.
func uniqueUser(prefix string) string {
	return prefix + uuid.NewString()[:8]
}

// publishedQuestionnaireBy is a published questionnaire whose creation is
// announced to traQ, so tests can count notifications.
func publishedQuestionnaireBy(admin string) openapi.PostQuestionnaireJSONRequestBody {
	params := newSampleQuestionnaire()
	params.Title = "idem-" + admin
	params.Admin = openapi.UsersAndGroups{Users: []string{admin}, Groups: []uuid.UUID{}}
	params.Target = openapi.UsersAndGroups{Users: []string{admin}, Groups: []uuid.UUID{}}
	params.IsPublished = true
	due := time.Now().Add(30 * 24 * time.Hour).Truncate(time.Second)
	params.ResponseDueDateTime = &due
	return params
}

func cleanupQuestionnairesOf(t *testing.T, admin string) {
	t.Helper()
	t.Cleanup(func() {
		questionnaires, err := IQuestionnaire.GetAdminQuestionnaires(context.Background(), admin)
		if err != nil {
			return
		}
		for _, questionnaire := range questionnaires {
			_ = q.DeleteQuestionnaire(newTestEchoContext(), questionnaire.ID)
		}
	})
}

// hookedIdempotencyKeyRepo lets a test pause one request at a chosen point to
// make two requests with the same key overlap deterministically.
type hookedIdempotencyKeyRepo struct {
	IdempotencyKeyRepository
	afterInsert func()
	afterGet    func()
}

func (r hookedIdempotencyKeyRepo) InsertIdempotencyKey(ctx context.Context, userID string, scope string, key string, requestHash string) (int, error) {
	id, err := r.IdempotencyKeyRepository.InsertIdempotencyKey(ctx, userID, scope, key, requestHash)
	if err == nil && r.afterInsert != nil {
		r.afterInsert()
	}
	return id, err
}

func (r hookedIdempotencyKeyRepo) GetIdempotencyKey(ctx context.Context, userID string, scope string, key string) (*model.IdempotencyKeys, error) {
	row, err := r.IdempotencyKeyRepository.GetIdempotencyKey(ctx, userID, scope, key)
	if r.afterGet != nil {
		r.afterGet()
	}
	return row, err
}

// overlapSameKey runs first and second so that second looks the key up while
// first has reserved it but not committed yet. second therefore has to wait
// for first's commit inside the database and then hit the unique constraint.
func overlapSameKey[T any](t *testing.T, first, second *questionnaireAPI, run func(*questionnaireAPI) (T, error)) (T, error, T, error) {
	t.Helper()
	firstReserved := make(chan struct{})
	secondLookedUp := make(chan struct{})
	var closeSecondLookedUp sync.Once
	first.setIdempotencyKeys(hookedIdempotencyKeyRepo{
		IdempotencyKeyRepository: model.NewIdempotencyKey(),
		afterInsert: func() {
			close(firstReserved)
			<-secondLookedUp
		},
	})
	second.setIdempotencyKeys(hookedIdempotencyKeyRepo{
		IdempotencyKeyRepository: model.NewIdempotencyKey(),
		afterGet:                 func() { closeSecondLookedUp.Do(func() { close(secondLookedUp) }) },
	})

	var firstRes T
	var firstErr error
	done := make(chan struct{})
	go func() {
		defer close(done)
		firstRes, firstErr = run(first)
	}()
	select {
	case <-firstReserved:
	case <-done:
		t.Fatalf("the first request finished without reserving the key: %v", firstErr)
	case <-time.After(10 * time.Second):
		t.Fatal("the first request never reserved the key")
	}
	secondRes, secondErr := run(second)
	<-done
	return firstRes, firstErr, secondRes, secondErr
}

func TestPostQuestionnaireWithIdempotencyKey(t *testing.T) {
	t.Parallel()

	t.Run("retrying with the same key after the read-back failed returns the committed questionnaire without creating or announcing it again", func(t *testing.T) {
		t.Parallel()
		admin := uniqueUser("iqreload")
		cleanupQuestionnairesOf(t, admin)
		webhook := &recordingWebhook{}
		key := uuid.NewString()
		params := publishedQuestionnaireBy(admin)
		failing, _ := newFaultyControllers(failOn("GetQuestionnaireInfo"), webhook)
		_, err := failing.PostQuestionnaireWithIdempotencyKey(newTestEchoContext(), params, admin, key)
		requireHTTPStatus(t, err, http.StatusInternalServerError)

		healthy, _ := newFaultyControllers(failOn(), webhook)
		retried, err := healthy.PostQuestionnaireWithIdempotencyKey(newTestEchoContext(), params, admin, key)

		require.NoError(t, err)
		created, err := IQuestionnaire.GetAdminQuestionnaires(context.Background(), admin)
		require.NoError(t, err)
		require.Len(t, created, 1, "the retry must not create a second questionnaire")
		assert.Equal(t, created[0].ID, retried.QuestionnaireId)
		assert.Equal(t, params.Title, retried.Title)
		assert.Len(t, webhook.messages, 1, "the creation must be announced only once")
		require.NotNil(t, failing.peek(), "the reminder is scheduled once, when the creation commits")
		assert.Equal(t, retried.QuestionnaireId, failing.peek().QuestionnaireID)
		assert.Nil(t, healthy.peek(), "the retry must not schedule the reminder again")
	})

	t.Run("a lost response is recovered by resending the same key", func(t *testing.T) {
		t.Parallel()
		admin := uniqueUser("iqresend")
		cleanupQuestionnairesOf(t, admin)
		webhook := &recordingWebhook{}
		controller, _ := newFaultyControllers(failOn(), webhook)
		key := uuid.NewString()
		params := publishedQuestionnaireBy(admin)

		first, err := controller.PostQuestionnaireWithIdempotencyKey(newTestEchoContext(), params, admin, key)
		require.NoError(t, err)
		second, err := controller.PostQuestionnaireWithIdempotencyKey(newTestEchoContext(), params, admin, key)
		require.NoError(t, err)

		assert.Equal(t, first, second)
		assert.Equal(t, 1, adminQuestionnaireCount(t, admin))
		assert.Len(t, webhook.messages, 1)
	})

	t.Run("without a key every request creates a questionnaire as before", func(t *testing.T) {
		t.Parallel()
		admin := uniqueUser("iqnokey")
		cleanupQuestionnairesOf(t, admin)
		params := publishedQuestionnaireBy(admin)

		first, err := q.PostQuestionnaireWithIdempotencyKey(newTestEchoContext(), params, admin, "")
		require.NoError(t, err)
		second, err := q.PostQuestionnaireWithIdempotencyKey(newTestEchoContext(), params, admin, "")
		require.NoError(t, err)

		assert.NotEqual(t, first.QuestionnaireId, second.QuestionnaireId)
		assert.Equal(t, 2, adminQuestionnaireCount(t, admin))
	})

	t.Run("reusing a key for a different questionnaire is rejected with 422", func(t *testing.T) {
		t.Parallel()
		admin := uniqueUser("iqdiff")
		cleanupQuestionnairesOf(t, admin)
		key := uuid.NewString()
		params := publishedQuestionnaireBy(admin)
		_, err := q.PostQuestionnaireWithIdempotencyKey(newTestEchoContext(), params, admin, key)
		require.NoError(t, err)

		params.Title += " (edited)"
		_, err = q.PostQuestionnaireWithIdempotencyKey(newTestEchoContext(), params, admin, key)

		requireHTTPStatus(t, err, http.StatusUnprocessableEntity)
		assert.Equal(t, 1, adminQuestionnaireCount(t, admin))
	})

	t.Run("the same key sent by different users creates a questionnaire for each", func(t *testing.T) {
		t.Parallel()
		alice, bob := uniqueUser("iqalice"), uniqueUser("iqbob")
		cleanupQuestionnairesOf(t, alice)
		cleanupQuestionnairesOf(t, bob)
		key := uuid.NewString()

		byAlice, err := q.PostQuestionnaireWithIdempotencyKey(newTestEchoContext(), publishedQuestionnaireBy(alice), alice, key)
		require.NoError(t, err)
		byBob, err := q.PostQuestionnaireWithIdempotencyKey(newTestEchoContext(), publishedQuestionnaireBy(bob), bob, key)
		require.NoError(t, err)

		assert.NotEqual(t, byAlice.QuestionnaireId, byBob.QuestionnaireId)
		assert.Equal(t, 1, adminQuestionnaireCount(t, alice))
		assert.Equal(t, 1, adminQuestionnaireCount(t, bob))
	})

	t.Run("concurrent requests with the same key create exactly one questionnaire", func(t *testing.T) {
		t.Parallel()
		admin := uniqueUser("iqconc")
		cleanupQuestionnairesOf(t, admin)
		webhook := &recordingWebhook{}
		first, _ := newFaultyControllers(failOn(), webhook)
		second, _ := newFaultyControllers(failOn(), webhook)
		key := uuid.NewString()
		params := publishedQuestionnaireBy(admin)

		firstRes, firstErr, secondRes, secondErr := overlapSameKey(t, first, second, func(c *questionnaireAPI) (openapi.QuestionnaireDetail, error) {
			return c.PostQuestionnaireWithIdempotencyKey(newTestEchoContext(), params, admin, key)
		})

		require.NoError(t, firstErr)
		require.NoError(t, secondErr, "the waiting request must succeed with the questionnaire created by the first one")
		assert.Equal(t, firstRes.QuestionnaireId, secondRes.QuestionnaireId)
		assert.Equal(t, 1, adminQuestionnaireCount(t, admin))
		assert.Len(t, webhook.messages, 1)
	})

	t.Run("resending the key after the questionnaire was deleted returns 404 instead of recreating it", func(t *testing.T) {
		t.Parallel()
		admin := uniqueUser("iqdel")
		cleanupQuestionnairesOf(t, admin)
		key := uuid.NewString()
		params := publishedQuestionnaireBy(admin)
		created, err := q.PostQuestionnaireWithIdempotencyKey(newTestEchoContext(), params, admin, key)
		require.NoError(t, err)
		require.NoError(t, q.DeleteQuestionnaire(newTestEchoContext(), created.QuestionnaireId))

		_, err = q.PostQuestionnaireWithIdempotencyKey(newTestEchoContext(), params, admin, key)

		requireHTTPStatus(t, err, http.StatusNotFound)
		assert.Zero(t, adminQuestionnaireCount(t, admin))
	})

	for _, key := range []string{strings.Repeat("a", 65), "has space", "日本語", "a/b"} {
		t.Run("malformed key "+key+" is rejected with 400 before anything is created", func(t *testing.T) {
			t.Parallel()
			admin := uniqueUser("iqbad")
			cleanupQuestionnairesOf(t, admin)

			_, err := q.PostQuestionnaireWithIdempotencyKey(newTestEchoContext(), publishedQuestionnaireBy(admin), admin, key)

			requireHTTPStatus(t, err, http.StatusBadRequest)
			assert.Zero(t, adminQuestionnaireCount(t, admin))
		})
	}

	t.Run("the longest allowed key is accepted", func(t *testing.T) {
		t.Parallel()
		admin := uniqueUser("iqlong")
		cleanupQuestionnairesOf(t, admin)

		_, err := q.PostQuestionnaireWithIdempotencyKey(newTestEchoContext(), publishedQuestionnaireBy(admin), admin, strings.Repeat("A-z_9", 12)+"abcd")

		require.NoError(t, err)
	})

	for _, step := range []string{"GetIdempotencyKey", "InsertIdempotencyKey", "SetIdempotencyKeyResource"} {
		t.Run("failure in "+step+" returns 500 without a trace, so the same key can create it later", func(t *testing.T) {
			t.Parallel()
			admin := uniqueUser("iqfail")
			cleanupQuestionnairesOf(t, admin)
			webhook := &recordingWebhook{}
			plan := failOn(step)
			failing, _ := newFaultyControllers(plan, webhook)
			key := uuid.NewString()
			params := publishedQuestionnaireBy(admin)

			_, err := failing.PostQuestionnaireWithIdempotencyKey(newTestEchoContext(), params, admin, key)

			requireHTTPStatus(t, err, http.StatusInternalServerError)
			require.True(t, plan.triggered())
			assert.Zero(t, adminQuestionnaireCount(t, admin))
			assert.Empty(t, webhook.messages)
			assert.Nil(t, failing.peek())

			_, err = q.PostQuestionnaireWithIdempotencyKey(newTestEchoContext(), params, admin, key)
			require.NoError(t, err)
			assert.Equal(t, 1, adminQuestionnaireCount(t, admin))
		})
	}
}

// questionnaireAllowingOneAnswer is a published questionnaire whose respondents
// may answer only once, so a duplicated submission would surface as 409.
func questionnaireAllowingOneAnswer(t *testing.T, admin string) openapi.QuestionnaireDetail {
	t.Helper()
	params := publishedQuestionnaireBy(admin)
	params.IsDuplicateAnswerAllowed = false
	detail, err := q.PostQuestionnaire(newTestEchoContext(), params)
	require.NoError(t, err)
	t.Cleanup(func() { _ = q.DeleteQuestionnaire(newTestEchoContext(), detail.QuestionnaireId) })
	return detail
}

func TestConcurrentResponsesToDifferentQuestionnaires(t *testing.T) {
	t.Parallel()
	// One user answering several single-response questionnaires hits adjacent
	// keys in the respondents index. Each questionnaire must accept one answer.
	user := uniqueUser("irgap")
	const n = 6
	var submit [n]func() error
	for i := range submit {
		detail := questionnaireAllowingOneAnswer(t, uniqueUser("iradmin"))
		answers := sampleAnswersFor(t, detail.QuestionnaireId, false)
		submit[i] = func() error {
			_, err := q.PostQuestionnaireResponse(newTestEchoContext(), detail.QuestionnaireId, answers, user)
			return err
		}
	}
	start := make(chan struct{})
	results := make(chan error, n)
	for _, post := range submit {
		go func() {
			<-start
			results <- post()
		}()
	}
	close(start)
	for range n {
		assert.NoError(t, <-results)
	}
}

func TestPostQuestionnaireResponseWithIdempotencyKey(t *testing.T) {
	t.Parallel()

	t.Run("retrying with the same key after the read-back failed returns the stored response instead of 409", func(t *testing.T) {
		t.Parallel()
		respondent := uniqueUser("irreload")
		detail := questionnaireAllowingOneAnswer(t, uniqueUser("iradmin"))
		key := uuid.NewString()
		answers := sampleAnswersFor(t, detail.QuestionnaireId, false)
		failing, _ := newFaultyControllers(failOn("GetRespondentDetail"), &recordingWebhook{})
		_, err := failing.PostQuestionnaireResponseWithIdempotencyKey(newTestEchoContext(), detail.QuestionnaireId, answers, respondent, key)
		requireHTTPStatus(t, err, http.StatusInternalServerError)

		healthy, _ := newFaultyControllers(failOn(), &recordingWebhook{})
		retried, err := healthy.PostQuestionnaireResponseWithIdempotencyKey(newTestEchoContext(), detail.QuestionnaireId, answers, respondent, key)

		require.NoError(t, err)
		stored := storedResponsesOf(t, respondent, detail.QuestionnaireId)
		require.Len(t, stored, 1, "the retry must not store a second response")
		assert.Equal(t, stored[0].ResponseID, retried.ResponseId)
		assert.Len(t, retried.Body, len(answers.Body))
	})

	t.Run("resending the key after the deadline passed still returns the stored response", func(t *testing.T) {
		t.Parallel()
		respondent := uniqueUser("irlate")
		detail := createQuestionnaireFor(t, uniqueUser("iradmin"), respondent, true)
		key := uuid.NewString()
		answers := sampleAnswersFor(t, detail.QuestionnaireId, false)
		first, err := q.PostQuestionnaireResponseWithIdempotencyKey(newTestEchoContext(), detail.QuestionnaireId, answers, respondent, key)
		require.NoError(t, err)
		require.NoError(t, IQuestionnaire.UpdateQuestionnaireLimit(context.Background(), detail.QuestionnaireId, null.TimeFrom(time.Now().Add(-time.Minute))))

		second, err := q.PostQuestionnaireResponseWithIdempotencyKey(newTestEchoContext(), detail.QuestionnaireId, answers, respondent, key)

		require.NoError(t, err)
		assert.Equal(t, first, second)
		assert.Len(t, storedResponsesOf(t, respondent, detail.QuestionnaireId), 1)
	})

	t.Run("without a key every request stores a response as before", func(t *testing.T) {
		t.Parallel()
		respondent := uniqueUser("irnokey")
		detail := createQuestionnaireFor(t, uniqueUser("iradmin"), respondent, true)
		answers := sampleAnswersFor(t, detail.QuestionnaireId, false)

		for range 2 {
			_, err := q.PostQuestionnaireResponseWithIdempotencyKey(newTestEchoContext(), detail.QuestionnaireId, answers, respondent, "")
			require.NoError(t, err)
		}

		assert.Len(t, storedResponsesOf(t, respondent, detail.QuestionnaireId), 2)
	})

	t.Run("reusing a key for different answers or another questionnaire is rejected with 422", func(t *testing.T) {
		t.Parallel()
		respondent := uniqueUser("irdiff")
		admin := uniqueUser("iradmin")
		detail := createQuestionnaireFor(t, admin, respondent, true)
		other := createQuestionnaireFor(t, admin, respondent, true)
		key := uuid.NewString()
		_, err := q.PostQuestionnaireResponseWithIdempotencyKey(newTestEchoContext(), detail.QuestionnaireId, sampleAnswersFor(t, detail.QuestionnaireId, false), respondent, key)
		require.NoError(t, err)

		asDraft := sampleAnswersFor(t, detail.QuestionnaireId, true)
		_, err = q.PostQuestionnaireResponseWithIdempotencyKey(newTestEchoContext(), detail.QuestionnaireId, asDraft, respondent, key)
		requireHTTPStatus(t, err, http.StatusUnprocessableEntity)
		_, err = q.PostQuestionnaireResponseWithIdempotencyKey(newTestEchoContext(), other.QuestionnaireId, sampleAnswersFor(t, other.QuestionnaireId, false), respondent, key)
		requireHTTPStatus(t, err, http.StatusUnprocessableEntity)

		assert.Len(t, storedResponsesOf(t, respondent, detail.QuestionnaireId), 1)
		assert.Empty(t, storedResponsesOf(t, respondent, other.QuestionnaireId))
	})

	t.Run("a key is scoped to the user and to the kind of operation", func(t *testing.T) {
		t.Parallel()
		alice, bob := uniqueUser("iralice"), uniqueUser("irbob")
		cleanupQuestionnairesOf(t, alice)
		key := uuid.NewString()
		// alice uses the key to create the questionnaire, then to answer it
		detail, err := q.PostQuestionnaireWithIdempotencyKey(newTestEchoContext(), publishedQuestionnaireBy(alice), alice, key)
		require.NoError(t, err)
		answers := sampleAnswersFor(t, detail.QuestionnaireId, false)

		byAlice, err := q.PostQuestionnaireResponseWithIdempotencyKey(newTestEchoContext(), detail.QuestionnaireId, answers, alice, key)
		require.NoError(t, err)
		byBob, err := q.PostQuestionnaireResponseWithIdempotencyKey(newTestEchoContext(), detail.QuestionnaireId, answers, bob, key)
		require.NoError(t, err)

		assert.NotEqual(t, byAlice.ResponseId, byBob.ResponseId)
		assert.Len(t, storedResponsesOf(t, alice, detail.QuestionnaireId), 1)
		assert.Len(t, storedResponsesOf(t, bob, detail.QuestionnaireId), 1)
	})

	t.Run("concurrent requests with the same key store exactly one response", func(t *testing.T) {
		t.Parallel()
		respondent := uniqueUser("irconc")
		detail := questionnaireAllowingOneAnswer(t, uniqueUser("iradmin"))
		first, _ := newFaultyControllers(failOn(), &recordingWebhook{})
		second, _ := newFaultyControllers(failOn(), &recordingWebhook{})
		key := uuid.NewString()
		answers := sampleAnswersFor(t, detail.QuestionnaireId, false)

		firstRes, firstErr, secondRes, secondErr := overlapSameKey(t, first, second, func(c *questionnaireAPI) (openapi.Response, error) {
			return c.PostQuestionnaireResponseWithIdempotencyKey(newTestEchoContext(), detail.QuestionnaireId, answers, respondent, key)
		})

		require.NoError(t, firstErr)
		require.NoError(t, secondErr, "the waiting request must not be rejected as a duplicated answer")
		assert.Equal(t, firstRes.ResponseId, secondRes.ResponseId)
		assert.Len(t, storedResponsesOf(t, respondent, detail.QuestionnaireId), 1)
	})

	t.Run("resending the key after the response was deleted returns 404 instead of storing it again", func(t *testing.T) {
		t.Parallel()
		respondent := uniqueUser("irdel")
		detail := createQuestionnaireFor(t, uniqueUser("iradmin"), respondent, true)
		key := uuid.NewString()
		answers := sampleAnswersFor(t, detail.QuestionnaireId, false)
		created, err := q.PostQuestionnaireResponseWithIdempotencyKey(newTestEchoContext(), detail.QuestionnaireId, answers, respondent, key)
		require.NoError(t, err)
		require.NoError(t, q.DeleteResponse(newTestEchoContext(), created.ResponseId))

		_, err = q.PostQuestionnaireResponseWithIdempotencyKey(newTestEchoContext(), detail.QuestionnaireId, answers, respondent, key)

		requireHTTPStatus(t, err, http.StatusNotFound)
		assert.Empty(t, storedResponsesOf(t, respondent, detail.QuestionnaireId))
	})

	t.Run("malformed key is rejected with 400 before anything is stored", func(t *testing.T) {
		t.Parallel()
		respondent := uniqueUser("irbad")
		detail := createQuestionnaireFor(t, uniqueUser("iradmin"), respondent, true)

		_, err := q.PostQuestionnaireResponseWithIdempotencyKey(newTestEchoContext(), detail.QuestionnaireId, sampleAnswersFor(t, detail.QuestionnaireId, false), respondent, "not a key")

		requireHTTPStatus(t, err, http.StatusBadRequest)
		assert.Empty(t, storedResponsesOf(t, respondent, detail.QuestionnaireId))
	})

	for _, step := range []string{"GetIdempotencyKey", "InsertIdempotencyKey", "SetIdempotencyKeyResource"} {
		t.Run("failure in "+step+" returns 500 without a trace, so the same key can store it later", func(t *testing.T) {
			t.Parallel()
			respondent := uniqueUser("irfail")
			detail := questionnaireAllowingOneAnswer(t, uniqueUser("iradmin"))
			plan := failOn(step)
			failing, _ := newFaultyControllers(plan, &recordingWebhook{})
			key := uuid.NewString()
			answers := sampleAnswersFor(t, detail.QuestionnaireId, false)

			_, err := failing.PostQuestionnaireResponseWithIdempotencyKey(newTestEchoContext(), detail.QuestionnaireId, answers, respondent, key)

			requireHTTPStatus(t, err, http.StatusInternalServerError)
			require.True(t, plan.triggered())
			assert.Empty(t, storedResponsesOf(t, respondent, detail.QuestionnaireId))

			_, err = q.PostQuestionnaireResponseWithIdempotencyKey(newTestEchoContext(), detail.QuestionnaireId, answers, respondent, key)
			require.NoError(t, err)
			assert.Len(t, storedResponsesOf(t, respondent, detail.QuestionnaireId), 1)
		})
	}
}
