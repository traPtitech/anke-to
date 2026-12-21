// anke-to コア状態遷移モデルと安全不変条件
module state_machine {
  import domain.* from "./domain"

  type Operation =
    | Init
    | CreateQuestionnaire
    | EditQuestionnaire
    | CloseQuestionnaire
    | DeleteQuestionnaire
    | ReadQuestionnaire
    | ReadResults
    | ReadMyResponses
    | ReadRemindStatus
    | EditRemindStatus
    | CreateResponse
    | ReadResponse
    | EditResponse
    | DeleteResponse
    | SendReminder

  type TargetSelection = NoTarget | IndividualTarget | AllMembersTarget

  pure val AdminUser: str = "admin"
  pure val TargetUser: str = "target"
  pure val OtherUser: str = "other"
  pure val AllUsers: Set[str] = Set(AdminUser, TargetUser, OtherUser)
  pure val QuestionnaireIds: Set[int] = Set(1, 2)
  pure val ResponseIds: Set[int] = Set(1, 2, 3)

  type Event = {
    operation: Operation,
    actor: str,
    questionnaireId: int,
    responseId: int,
    isDraft: bool,
    nextPublished: bool,
    nextAnonymous: bool,
    nextDuplicateAllowed: bool,
    nextHasDueDate: bool,
    nextViewableBy: ResponseViewableBy,
    nextTargetSelection: TargetSelection,
    nextRemindEnabled: bool,
    requestedAllMentionAdmin: bool,
    decision: Decision,
    notified: bool,
    respondentHidden: bool,
    expectedRemindEnabled: bool,
    reminderRecipients: Set[str],
    allMentionTarget: bool,
    wasPublished: bool,
    wasAnonymous: bool,
    wasSubmitted: bool,
    wasQuestionnaireDeleted: bool,
    wasResponseDeleted: bool,
  }

  var questionnaires: int -> Questionnaire
  var responses: int -> Response
  var nextQuestionnaireId: int
  var nextResponseId: int
  var lastEvent: Event

  pure val MissingQuestionnaire: Questionnaire = {
    isDeleted: true,
    isPublished: false,
    isAnonymous: true,
    isDuplicateAnswerAllowed: false,
    hasDueDate: false,
    isDueOver: false,
    responseViewableBy: Admins,
    admins: Set(),
    targets: Set(),
    remindEnabledUsers: Set(),
    remindDisabledUsers: Set(),
  }

  pure val MissingResponse: Response = {
    questionnaireId: 0,
    respondent: "",
    isDraft: false,
    isDeleted: true,
  }

  pure val EmptyEvent: Event = {
    operation: Init,
    actor: "",
    questionnaireId: 0,
    responseId: 0,
    isDraft: false,
    nextPublished: false,
    nextAnonymous: false,
    nextDuplicateAllowed: false,
    nextHasDueDate: false,
    nextViewableBy: Admins,
    nextTargetSelection: IndividualTarget,
    nextRemindEnabled: false,
    requestedAllMentionAdmin: false,
    decision: Allowed,
    notified: false,
    respondentHidden: true,
    expectedRemindEnabled: false,
    reminderRecipients: Set(),
    allMentionTarget: false,
    wasPublished: false,
    wasAnonymous: false,
    wasSubmitted: false,
    wasQuestionnaireDeleted: false,
    wasResponseDeleted: false,
  }

  pure def targetsOfSelection(selection: TargetSelection): Set[str] = match selection {
    | NoTarget => Set()
    | IndividualTarget => Set(TargetUser)
    | AllMembersTarget => Set(AllMentionUser)
  }

  def questionnaireOf(id: int): Questionnaire = {
    if (questionnaires.keys().contains(id)) questionnaires.get(id)
    else MissingQuestionnaire
  }

  def responseOf(id: int): Response = {
    if (responses.keys().contains(id)) responses.get(id)
    else MissingResponse
  }

  def hasSubmittedResponse(user: str, qid: int): bool = {
    responses.keys().exists(rid => {
      val r = responses.get(rid)
      r.questionnaireId == qid and isOwner(r, user) and isSubmitted(r)
    })
  }

  def hasActiveResponse(user: str, qid: int): bool = {
    responses.keys().exists(rid => {
      val r = responses.get(rid)
      r.questionnaireId == qid and isOwner(r, user) and not(r.isDeleted)
    })
  }

  def submittedUsersOf(qid: int): Set[str] = {
    responses.keys().filter(rid => {
      val r = responses.get(rid)
      r.questionnaireId == qid and isSubmitted(r)
    }).map(rid => responses.get(rid).respondent)
  }

  action keepState(ev: Event): bool = all {
    questionnaires' = questionnaires,
    responses' = responses,
    nextQuestionnaireId' = nextQuestionnaireId,
    nextResponseId' = nextResponseId,
    lastEvent' = ev,
  }

  action withQuestionnaire(qid: int, q: Questionnaire, ev: Event): bool = all {
    questionnaires' = questionnaires.put(qid, q),
    responses' = responses,
    nextQuestionnaireId' = nextQuestionnaireId,
    nextResponseId' = nextResponseId,
    lastEvent' = ev,
  }

  action withResponse(rid: int, r: Response, ev: Event): bool = all {
    questionnaires' = questionnaires,
    responses' = responses.put(rid, r),
    nextQuestionnaireId' = nextQuestionnaireId,
    nextResponseId' = nextResponseId,
    lastEvent' = ev,
  }

  action init = all {
    questionnaires' = Map(),
    responses' = Map(),
    nextQuestionnaireId' = 1,
    nextResponseId' = 1,
    lastEvent' = EmptyEvent,
  }

  action createQuestionnaire = {
    nondet actor = AllUsers.oneOf()
    nondet published = Set(false, true).oneOf()
    nondet anonymous = Set(false, true).oneOf()
    nondet allowDuplicate = Set(false, true).oneOf()
    nondet hasDueDate = Set(false, true).oneOf()
    nondet viewableBy = Set(Admins, Respondents, Anyone).oneOf()
    nondet targetSelection = Set(NoTarget, IndividualTarget, AllMembersTarget).oneOf()
    nondet adminAllMention = Set(false, true).oneOf()
    val proposedAdmins = if (adminAllMention) Set(actor, AllMentionUser) else Set(actor)
    val decision = validateAdministrators(proposedAdmins)
    val targets = targetsOfSelection(targetSelection)
    all {
      nextQuestionnaireId <= 2,
      if (decision == Allowed) {
        val qid = nextQuestionnaireId
        val createdQ: Questionnaire = {
          isDeleted: false,
          isPublished: published,
          isAnonymous: anonymous,
          isDuplicateAnswerAllowed: allowDuplicate,
          hasDueDate: hasDueDate,
          isDueOver: false,
          responseViewableBy: viewableBy,
          admins: proposedAdmins,
          targets: targets,
          remindEnabledUsers: Set(),
          remindDisabledUsers: Set(),
        }
        all {
          questionnaires' = questionnaires.put(qid, createdQ),
          responses' = responses,
          nextQuestionnaireId' = nextQuestionnaireId + 1,
          nextResponseId' = nextResponseId,
          lastEvent' = {
            ...EmptyEvent,
            operation: CreateQuestionnaire,
            actor: actor,
            questionnaireId: qid,
            nextPublished: published,
            nextAnonymous: anonymous,
            nextDuplicateAllowed: allowDuplicate,
            nextHasDueDate: hasDueDate,
            nextViewableBy: viewableBy,
            nextTargetSelection: targetSelection,
            requestedAllMentionAdmin: adminAllMention,
            decision: Created,
            notified: published,
            allMentionTarget: targets.contains(AllMentionUser),
          },
        }
      } else {
        keepState({
          ...EmptyEvent,
          operation: CreateQuestionnaire,
          actor: actor,
          nextPublished: published,
          nextAnonymous: anonymous,
          nextDuplicateAllowed: allowDuplicate,
          nextHasDueDate: hasDueDate,
          nextViewableBy: viewableBy,
          nextTargetSelection: targetSelection,
          requestedAllMentionAdmin: adminAllMention,
          decision: decision,
          notified: false,
          allMentionTarget: targets.contains(AllMentionUser),
        })
      },
    }
  }

  action editQuestionnaire = {
    nondet actor = AllUsers.oneOf()
    nondet qid = QuestionnaireIds.oneOf()
    nondet nextPublished = Set(false, true).oneOf()
    nondet nextAnonymous = Set(false, true).oneOf()
    nondet nextDuplicateAllowed = Set(false, true).oneOf()
    nondet nextHasDueDate = Set(false, true).oneOf()
    nondet nextViewableBy = Set(Admins, Respondents, Anyone).oneOf()
    nondet targetSelection = Set(NoTarget, IndividualTarget, AllMembersTarget).oneOf()
    nondet adminAllMention = Set(false, true).oneOf()
    val q = questionnaireOf(qid)
    val qExists = questionnaires.keys().contains(qid)
    val proposedAdmins = if (adminAllMention) Set(actor, AllMentionUser) else q.admins
    // 管理者認可ミドルウェアが先に評価されるため、存在しない・削除済みアンケートへの管理操作も Forbidden になる
    val decision =
      if (not(isAdmin(q, actor))) Forbidden
      else if (not(qExists) or q.isDeleted) NotFound
      else if (validateAdministrators(proposedAdmins) != Allowed) InvalidAdministrator
      else authorizeAnonymityChange(q.isAnonymous, nextAnonymous)
    val nextTargets = targetsOfSelection(targetSelection)
    val baseEvent: Event = {
      ...EmptyEvent,
      operation: EditQuestionnaire,
      actor: actor,
      questionnaireId: qid,
      nextPublished: nextPublished,
      nextAnonymous: nextAnonymous,
      nextDuplicateAllowed: nextDuplicateAllowed,
      nextHasDueDate: nextHasDueDate,
      nextViewableBy: nextViewableBy,
      nextTargetSelection: targetSelection,
      requestedAllMentionAdmin: adminAllMention,
      decision: decision,
      allMentionTarget: nextTargets.contains(AllMentionUser),
      wasPublished: q.isPublished,
      wasAnonymous: q.isAnonymous,
      wasQuestionnaireDeleted: if (qExists) q.isDeleted else false,
    }
    if (decision == Allowed) {
      val updatedQ: Questionnaire = {
        ...q,
        isPublished: nextPublished,
        isAnonymous: nextAnonymous,
        isDuplicateAnswerAllowed: nextDuplicateAllowed,
        hasDueDate: nextHasDueDate,
        isDueOver: false,
        responseViewableBy: nextViewableBy,
        admins: proposedAdmins,
        targets: nextTargets,
      }
      withQuestionnaire(qid, updatedQ, { ...baseEvent, notified: shouldNotifyPublished(q.isPublished, nextPublished) })
    } else {
      keepState({ ...baseEvent, notified: false })
    }
  }

  action closeQuestionnaire = {
    nondet actor = AllUsers.oneOf()
    nondet qid = QuestionnaireIds.oneOf()
    val q = questionnaireOf(qid)
    val qExists = questionnaires.keys().contains(qid)
    val decision =
      if (not(isAdmin(q, actor))) Forbidden
      else if (not(qExists) or q.isDeleted) NotFound
      else Allowed
    val ev: Event = {
      ...EmptyEvent,
      operation: CloseQuestionnaire,
      actor: actor,
      questionnaireId: qid,
      decision: decision,
      wasQuestionnaireDeleted: if (qExists) q.isDeleted else false,
    }
    if (decision == Allowed) withQuestionnaire(qid, { ...q, hasDueDate: true, isDueOver: true }, ev)
    else keepState(ev)
  }

  action deleteQuestionnaire = {
    nondet actor = AllUsers.oneOf()
    nondet qid = QuestionnaireIds.oneOf()
    val q = questionnaireOf(qid)
    val qExists = questionnaires.keys().contains(qid)
    val decision =
      if (not(isAdmin(q, actor))) Forbidden
      else if (not(qExists) or q.isDeleted) NotFound
      else Allowed
    val ev: Event = {
      ...EmptyEvent,
      operation: DeleteQuestionnaire,
      actor: actor,
      questionnaireId: qid,
      decision: decision,
      wasQuestionnaireDeleted: if (qExists) q.isDeleted else false,
    }
    if (decision == Allowed) withQuestionnaire(qid, { ...q, isDeleted: true, admins: Set() }, ev)
    else keepState(ev)
  }

  action readQuestionnaire = {
    nondet actor = AllUsers.oneOf()
    nondet qid = QuestionnaireIds.oneOf()
    val q = questionnaireOf(qid)
    val decision = authorizeQuestionnaireRead(q, actor)
    keepState({
      ...EmptyEvent,
      operation: ReadQuestionnaire,
      actor: actor,
      questionnaireId: qid,
      decision: decision,
      wasQuestionnaireDeleted: q.isDeleted,
    })
  }

  action readResults = {
    nondet actor = AllUsers.oneOf()
    nondet qid = QuestionnaireIds.oneOf()
    val q = questionnaireOf(qid)
    val decision = authorizeResultRead(q, actor, hasSubmittedResponse(actor, qid))
    keepState({
      ...EmptyEvent,
      operation: ReadResults,
      actor: actor,
      questionnaireId: qid,
      decision: decision,
      respondentHidden: if (decision == Allowed) q.isAnonymous else true,
      wasQuestionnaireDeleted: q.isDeleted,
    })
  }

  action readMyResponses = {
    nondet actor = AllUsers.oneOf()
    keepState({
      ...EmptyEvent,
      operation: ReadMyResponses,
      actor: actor,
      decision: Allowed,
    })
  }

  action readRemindStatus = {
    nondet actor = AllUsers.oneOf()
    nondet qid = QuestionnaireIds.oneOf()
    val q = questionnaireOf(qid)
    val decision = authorizeQuestionnaireRead(q, actor)
    keepState({
      ...EmptyEvent,
      operation: ReadRemindStatus,
      actor: actor,
      questionnaireId: qid,
      decision: decision,
      expectedRemindEnabled: if (decision == Allowed) isRemindEnabledForUser(q, actor) else false,
      allMentionTarget: q.targets.contains(AllMentionUser),
      wasQuestionnaireDeleted: q.isDeleted,
    })
  }

  action editRemindStatus = {
    nondet actor = AllUsers.oneOf()
    nondet qid = QuestionnaireIds.oneOf()
    nondet nextRemindEnabled = Set(false, true).oneOf()
    val q = questionnaireOf(qid)
    val decision = authorizeQuestionnaireRead(q, actor)
    val ev: Event = {
      ...EmptyEvent,
      operation: EditRemindStatus,
      actor: actor,
      questionnaireId: qid,
      nextRemindEnabled: nextRemindEnabled,
      decision: decision,
      wasQuestionnaireDeleted: q.isDeleted,
    }
    if (decision == Allowed) {
      val updatedQ: Questionnaire = {
        ...q,
        remindEnabledUsers: if (nextRemindEnabled) q.remindEnabledUsers.union(Set(actor)) else q.remindEnabledUsers.exclude(Set(actor)),
        remindDisabledUsers: if (nextRemindEnabled) q.remindDisabledUsers.exclude(Set(actor)) else q.remindDisabledUsers.union(Set(actor)),
      }
      withQuestionnaire(qid, updatedQ, ev)
    } else {
      keepState(ev)
    }
  }

  action createResponse = {
    nondet actor = AllUsers.oneOf()
    nondet qid = QuestionnaireIds.oneOf()
    nondet isDraft = Set(false, true).oneOf()
    val q = questionnaireOf(qid)
    val decision = authorizeResponseCreate(q, actor, hasActiveResponse(actor, qid))
    all {
      nextResponseId <= 3,
      if (decision == Created) {
        val rid = nextResponseId
        val createdR: Response = {
          questionnaireId: qid,
          respondent: actor,
          isDraft: isDraft,
          isDeleted: false,
        }
        all {
          questionnaires' = questionnaires,
          responses' = responses.put(rid, createdR),
          nextQuestionnaireId' = nextQuestionnaireId,
          nextResponseId' = nextResponseId + 1,
          lastEvent' = {
            ...EmptyEvent,
            operation: CreateResponse,
            actor: actor,
            questionnaireId: qid,
            responseId: rid,
            isDraft: isDraft,
            decision: Created,
            respondentHidden: q.isAnonymous,
            wasQuestionnaireDeleted: q.isDeleted,
          },
        }
      } else {
        keepState({
          ...EmptyEvent,
          operation: CreateResponse,
          actor: actor,
          questionnaireId: qid,
          isDraft: isDraft,
          decision: decision,
          wasQuestionnaireDeleted: q.isDeleted,
        })
      },
    }
  }

  action readResponse = {
    nondet actor = AllUsers.oneOf()
    nondet rid = ResponseIds.oneOf()
    val r = responseOf(rid)
    val qid = if (responses.keys().contains(rid)) r.questionnaireId else 0
    val q = questionnaireOf(qid)
    val decision = authorizeResponseRead(q, r, actor, hasSubmittedResponse(actor, qid))
    keepState({
      ...EmptyEvent,
      operation: ReadResponse,
      actor: actor,
      questionnaireId: qid,
      responseId: rid,
      decision: decision,
      respondentHidden: if (decision == Allowed) q.isAnonymous else true,
      wasQuestionnaireDeleted: q.isDeleted,
      wasResponseDeleted: r.isDeleted,
    })
  }

  action editResponse = {
    nondet actor = AllUsers.oneOf()
    nondet rid = ResponseIds.oneOf()
    nondet isDraft = Set(false, true).oneOf()
    val r = responseOf(rid)
    val qid = if (responses.keys().contains(rid)) r.questionnaireId else 0
    val q = questionnaireOf(qid)
    val authDecision = authorizeResponseMutation(q, r, actor)
    val decision =
      if (authDecision != Allowed) authDecision
      else authorizeResponseDraftTransition(not(r.isDraft), isDraft)
    val ev: Event = {
      ...EmptyEvent,
      operation: EditResponse,
      actor: actor,
      questionnaireId: qid,
      responseId: rid,
      isDraft: isDraft,
      decision: decision,
      wasSubmitted: isSubmitted(r),
      wasQuestionnaireDeleted: q.isDeleted,
      wasResponseDeleted: r.isDeleted,
    }
    if (decision == Allowed) {
      val updatedR: Response = { ...r, isDraft: if (not(r.isDraft)) false else isDraft }
      withResponse(rid, updatedR, ev)
    } else {
      keepState(ev)
    }
  }

  action deleteResponse = {
    nondet actor = AllUsers.oneOf()
    nondet rid = ResponseIds.oneOf()
    val r = responseOf(rid)
    val qid = if (responses.keys().contains(rid)) r.questionnaireId else 0
    val q = questionnaireOf(qid)
    val decision = authorizeResponseMutation(q, r, actor)
    val ev: Event = {
      ...EmptyEvent,
      operation: DeleteResponse,
      actor: actor,
      questionnaireId: qid,
      responseId: rid,
      decision: decision,
      wasQuestionnaireDeleted: q.isDeleted,
      wasResponseDeleted: r.isDeleted,
    }
    if (decision == Allowed) withResponse(rid, { ...r, isDeleted: true }, ev)
    else keepState(ev)
  }

  action sendReminder = {
    nondet qid = QuestionnaireIds.oneOf()
    val qExists = questionnaires.keys().contains(qid)
    val q = questionnaireOf(qid)
    val recipients = if (qExists) reminderRecipients(q, AllUsers, submittedUsersOf(qid)) else Set()
    keepState({
      ...EmptyEvent,
      operation: SendReminder,
      questionnaireId: qid,
      decision: Allowed,
      notified: shouldNotifyReminder(recipients),
      reminderRecipients: recipients,
      allMentionTarget: q.targets.contains(AllMentionUser),
      wasQuestionnaireDeleted: q.isDeleted,
    })
  }

  action step = any {
    createQuestionnaire,
    editQuestionnaire,
    closeQuestionnaire,
    deleteQuestionnaire,
    readQuestionnaire,
    readResults,
    readMyResponses,
    readRemindStatus,
    editRemindStatus,
    createResponse,
    readResponse,
    editResponse,
    deleteResponse,
    sendReminder,
  }

  // ===== 安全不変条件 =====

  // 1. 非公開アンケートの閲覧・設定系エンドポイントは非管理者に対して常に失敗する
  val InvUnpublishedQuestionnaireHiddenFromNonAdmins: bool = {
    val q = questionnaireOf(lastEvent.questionnaireId)
    val unpublished = not(q.isDeleted) and not(q.isPublished)
    val nonAdmin = not(isAdmin(q, lastEvent.actor))
    val readOps = Set(ReadQuestionnaire, ReadResults, ReadResponse, ReadRemindStatus, EditRemindStatus)
    (unpublished and nonAdmin and readOps.contains(lastEvent.operation)) implies
      (lastEvent.decision == Forbidden or lastEvent.decision == NotFound)
  }

  // 2. 非公開アンケートへの回答の作成・編集・削除は管理者であっても許可されない
  val InvUnpublishedQuestionnaireRejectsResponses: bool = {
    val q = questionnaireOf(lastEvent.questionnaireId)
    val unpublished = questionnaires.keys().contains(lastEvent.questionnaireId) and not(q.isPublished)
    val writeOps = Set(CreateResponse, EditResponse, DeleteResponse)
    (unpublished and writeOps.contains(lastEvent.operation)) implies not(isDecisionAccepted(lastEvent.decision))
  }

  // 3. 重複回答が禁止されているとき、下書きを含む有効回答が既にあれば新規回答を作成できない
  val InvDuplicateResponseForbidden: bool = {
    if (lastEvent.operation != CreateResponse or not(questionnaires.keys().contains(lastEvent.questionnaireId))) true
    else {
      val q = questionnaires.get(lastEvent.questionnaireId)
      val activeForActor = responses.keys().filter(rid => {
        val r = responses.get(rid)
        r.questionnaireId == lastEvent.questionnaireId and isOwner(r, lastEvent.actor) and not(r.isDeleted)
      }).size()
      (lastEvent.decision == Created) implies (q.isDuplicateAnswerAllowed or activeForActor == 1)
    }
  }

  // 4. 匿名設定は単調増加であり、一度匿名にしたアンケートは記名へ戻せない
  val InvAnonymityIsMonotonic: bool = {
    if (lastEvent.operation == EditQuestionnaire and lastEvent.decision == Allowed and lastEvent.wasAnonymous)
      questionnaires.get(lastEvent.questionnaireId).isAnonymous
    else true
  }

  // 5. 匿名アンケートの回答レスポンスは回答者 ID を常に秘匿する
  val InvAnonymousResponseHidesRespondent: bool = {
    val q = questionnaireOf(lastEvent.questionnaireId)
    val responseReadOps = Set(ReadResults, ReadResponse, CreateResponse)
    val readsResp = responseReadOps.contains(lastEvent.operation) and isDecisionAccepted(lastEvent.decision)
    (q.isAnonymous and readsResp) implies lastEvent.respondentHidden
  }

  // 6. 一度提出した回答は下書きへ戻せない
  val InvSubmittedResponseNeverRevertsToDraft: bool = {
    if (lastEvent.operation == EditResponse and lastEvent.decision == Allowed and lastEvent.wasSubmitted)
      not(responses.get(lastEvent.responseId).isDraft)
    else true
  }

  // 7. 論理削除されたアンケート・回答は再公開・再変更・閲覧できない
  val InvDeletedRecordsStayInaccessible: bool = {
    val qStaysDeleted =
      if (lastEvent.wasQuestionnaireDeleted and questionnaires.keys().contains(lastEvent.questionnaireId))
        questionnaires.get(lastEvent.questionnaireId).isDeleted
      else true
    val rStaysDeleted =
      if (lastEvent.wasResponseDeleted and responses.keys().contains(lastEvent.responseId))
        responses.get(lastEvent.responseId).isDeleted
      else true
    val adminMutationOps = Set(EditQuestionnaire, CloseQuestionnaire, DeleteQuestionnaire)
    val resourceOps = Set(
      ReadQuestionnaire, ReadResults, ReadRemindStatus, EditRemindStatus,
      CreateResponse, ReadResponse, EditResponse, DeleteResponse,
    )
    val deletedRejected =
      if (not(lastEvent.wasQuestionnaireDeleted) and not(lastEvent.wasResponseDeleted)) true
      else if (adminMutationOps.contains(lastEvent.operation)) lastEvent.decision != Allowed
      else if (resourceOps.contains(lastEvent.operation)) lastEvent.decision == NotFound
      else true
    qStaysDeleted and rStaysDeleted and deletedRejected
  }

  // 8. 公開通知は公開状態で新規作成した場合、または編集で非公開 -> 公開へ遷移したときだけ送信される
  val InvPublishNotificationMatchesTransition: bool = {
    if (lastEvent.operation == CreateQuestionnaire and lastEvent.decision == Created)
      lastEvent.notified == lastEvent.nextPublished
    else if (lastEvent.operation == EditQuestionnaire) {
      if (lastEvent.decision == Allowed)
        lastEvent.notified == shouldNotifyPublished(lastEvent.wasPublished, lastEvent.nextPublished)
      else not(lastEvent.notified)
    } else true
  }

  // 9. 全員対象識別子 "traP" はどのアンケートの管理者にも含まれない
  val InvAllMentionNotAdmin: bool = {
    val noAdminHasAllMention = questionnaires.keys().forall(id =>
      not(questionnaires.get(id).admins.contains(AllMentionUser))
    )
    val rejectedWhenRequested =
      if ((lastEvent.operation == CreateQuestionnaire or lastEvent.operation == EditQuestionnaire) and lastEvent.requestedAllMentionAdmin)
        not(isDecisionAccepted(lastEvent.decision))
      else true
    noAdminHasAllMention and rejectedWhenRequested
  }

  // 10. 削除・非公開・期限なし・期限切れ・送信先 0 件のときはリマインド Webhook を送らず、"traP" 自体もメンションしない
  val InvReminderSkipsIneligibleOrEmpty: bool = {
    if (lastEvent.operation != SendReminder) true
    else {
      val qExists = questionnaires.keys().contains(lastEvent.questionnaireId)
      val q = questionnaireOf(lastEvent.questionnaireId)
      val ineligible = not(qExists) or q.isDeleted or not(q.isPublished) or not(q.hasDueDate) or q.isDueOver
      all {
        ineligible implies (not(lastEvent.notified) and lastEvent.reminderRecipients.size() == 0),
        (lastEvent.reminderRecipients.size() == 0) implies not(lastEvent.notified),
        not(lastEvent.reminderRecipients.contains(AllMentionUser)),
      }
    }
  }

  // 11. 送信対象アンケートの各リマインド送信先は、全実ユーザーにおける myRemindStatus == true かつ未提出と厳密に一致する
  val InvReminderMatchesMyRemindStatus: bool = {
    if (lastEvent.operation != SendReminder) true
    else {
      val qExists = questionnaires.keys().contains(lastEvent.questionnaireId)
      val q = questionnaireOf(lastEvent.questionnaireId)
      val eligible = qExists and not(q.isDeleted) and q.isPublished and q.hasDueDate and not(q.isDueOver)
      eligible implies AllUsers.forall(u =>
        lastEvent.reminderRecipients.contains(u) ==
          (isRemindEnabledForUser(q, u) and not(submittedUsersOf(lastEvent.questionnaireId).contains(u)))
      )
    }
  }

  val AllInvariants: bool = all {
    InvUnpublishedQuestionnaireHiddenFromNonAdmins,
    InvUnpublishedQuestionnaireRejectsResponses,
    InvDuplicateResponseForbidden,
    InvAnonymityIsMonotonic,
    InvAnonymousResponseHidesRespondent,
    InvSubmittedResponseNeverRevertsToDraft,
    InvDeletedRecordsStayInaccessible,
    InvPublishNotificationMatchesTransition,
    InvAllMentionNotAdmin,
    InvReminderSkipsIneligibleOrEmpty,
    InvReminderMatchesMyRemindStatus,
  }

  run questionnaireAndResponseLifecycleTest = {
    val allMembers: Set[str] = AllUsers
    val draftAllMentionQ: Questionnaire = {
      ...allMentionQuestionnaire,
      isPublished: false,
    }
    init
    .then(all {
      questionnaires' = Map(1 -> draftAllMentionQ),
      responses' = responses,
      nextQuestionnaireId' = 2,
      nextResponseId' = 1,
      lastEvent' = { ...EmptyEvent, operation: CreateQuestionnaire, actor: AdminUser, questionnaireId: 1, decision: Created, notified: false },
    })
    .then(all {
      assert(authorizeQuestionnaireRead(draftAllMentionQ, TargetUser) == Forbidden),
      assert(authorizeResponseCreate(draftAllMentionQ, AdminUser, false) == RejectUnpublishedOrOverdue),
      assert(authorizeResponseCreate(draftAllMentionQ, TargetUser, false) == Forbidden),
      assert(validateAdministrators(Set(AllMentionUser)) == InvalidAdministrator),
      assert(shouldNotifyPublished(false, true)),
      assert(not(shouldNotifyPublished(true, true))),
      assert(authorizeResponseCreate({ ...allMentionQuestionnaire, isDuplicateAnswerAllowed: false }, TargetUser, true) == DuplicateResponse),
      assert(isRemindEnabledForUser(allMentionQuestionnaire, OtherUser)),
      assert(reminderRecipients(allMentionQuestionnaire, allMembers, Set(AdminUser)) == Set(TargetUser, OtherUser)),
      assert(not(shouldNotifyReminder(reminderRecipients(draftAllMentionQ, allMembers, Set())))),
      assert(authorizeAnonymityChange(true, false) == DisallowMutation),
      questionnaires' = questionnaires,
      responses' = responses,
      nextQuestionnaireId' = nextQuestionnaireId,
      nextResponseId' = nextResponseId,
      lastEvent' = lastEvent,
    })
  }
}
