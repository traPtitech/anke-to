// anke-to コアドメインのユビキタス言語と純粋ポリシー仕様
//
// 用語対応（OpenAPI / UI / バックエンド実装との統一語彙）:
//   - Questionnaire            : アンケート
//   - isPublished              : 公開中 (true) / 非公開・下書き (false)
//   - isAnonymous              : 匿名回答 (true) / 記名回答 (false)
//   - isDuplicateAnswerAllowed : 重複回答許可
//   - isDueOver                : 回答期限切れ
//   - ResponseViewableBy       : 結果の公開範囲 (Admins: 管理者のみ / Respondents: 回答者のみ / Anyone: 全体)
//   - Response                 : 回答 (isDraft: 下書き / false なら提出済み)
//   - AllMentionUser ("traP")  : 全員対象を表す疑似識別子（対象者専用であり管理者には設定不可）
module domain {
  pure val AllMentionUser: str = "traP"

  type ResponseViewableBy = Admins | Respondents | Anyone

  type Decision =
    | Allowed
    | Created
    | NotFound
    | Forbidden
    | RejectUnpublishedOrOverdue
    | DisallowMutation
    | DuplicateResponse
    | CannotRevertSubmittedToDraft
    | InvalidAdministrator

  type Questionnaire = {
    isDeleted: bool,
    isPublished: bool,
    isAnonymous: bool,
    isDuplicateAnswerAllowed: bool,
    hasDueDate: bool,
    isDueOver: bool,
    responseViewableBy: ResponseViewableBy,
    admins: Set[str],
    targets: Set[str],
    remindEnabledUsers: Set[str],
    remindDisabledUsers: Set[str],
  }

  type Response = {
    questionnaireId: int,
    respondent: str,
    isDraft: bool,
    isDeleted: bool,
  }

  pure def isAdmin(q: Questionnaire, user: str): bool = {
    not(q.isDeleted) and user != AllMentionUser and q.admins.contains(user)
  }

  pure def isTarget(q: Questionnaire, user: str): bool = {
    q.targets.contains(user) or q.targets.contains(AllMentionUser)
  }

  pure def isOwner(r: Response, user: str): bool = {
    r.respondent == user
  }

  pure def isSubmitted(r: Response): bool = {
    not(r.isDeleted) and not(r.isDraft)
  }

  pure def isDecisionAccepted(decision: Decision): bool = {
    decision == Allowed or decision == Created
  }

  // "traP" は全メンバーを表す対象者専用識別子のまま権限境界へ混ぜないため、管理者としては常に拒否する
  pure def validateAdministrators(admins: Set[str]): Decision = {
    if (admins.size() == 0 or admins.contains(AllMentionUser)) InvalidAdministrator
    else Allowed
  }

  pure def authorizeQuestionnaireRead(q: Questionnaire, user: str): Decision = {
    if (q.isDeleted) NotFound
    else if (not(q.isPublished) and not(isAdmin(q, user))) Forbidden
    else Allowed
  }

  pure def authorizeResultRead(
    q: Questionnaire,
    user: str,
    hasSubmittedResponse: bool
  ): Decision = {
    if (q.isDeleted) NotFound
    else if (not(q.isPublished) and not(isAdmin(q, user))) Forbidden
    else match q.responseViewableBy {
      | Admins => if (isAdmin(q, user)) Allowed else Forbidden
      | Respondents => if (isAdmin(q, user) or hasSubmittedResponse) Allowed else Forbidden
      | Anyone => Allowed
    }
  }

  pure def authorizeResponseRead(
    q: Questionnaire,
    r: Response,
    user: str,
    hasSubmittedResponse: bool
  ): Decision = {
    if (r.isDeleted or q.isDeleted) NotFound
    else if (isOwner(r, user)) {
      if (not(q.isPublished) and not(isAdmin(q, user))) Forbidden else Allowed
    } else if (r.isDraft) {
      // 他者の下書きは存在自体を秘匿する必要があるため、403 ではなく 404 を返す
      NotFound
    } else {
      authorizeResultRead(q, user, hasSubmittedResponse)
    }
  }

  pure def authorizeResponseCreate(
    q: Questionnaire,
    user: str,
    hasActiveResponse: bool
  ): Decision = {
    if (q.isDeleted) NotFound
    else if (not(q.isPublished) and not(isAdmin(q, user))) Forbidden
    else if (not(q.isPublished) or q.isDueOver) RejectUnpublishedOrOverdue
    else if (not(q.isDuplicateAnswerAllowed) and hasActiveResponse) DuplicateResponse
    else Created
  }

  pure def authorizeResponseMutation(
    q: Questionnaire,
    r: Response,
    user: str
  ): Decision = {
    if (r.isDeleted or q.isDeleted) NotFound
    else if (not(q.isPublished) and not(isAdmin(q, user))) Forbidden
    else if (not(isOwner(r, user))) Forbidden
    else if (not(q.isPublished) or q.isDueOver) DisallowMutation
    else Allowed
  }

  pure def authorizeResponseDraftTransition(currentlySubmitted: bool, nextIsDraft: bool): Decision = {
    if (currentlySubmitted and nextIsDraft) CannotRevertSubmittedToDraft
    else Allowed
  }

  pure def authorizeAnonymityChange(currentlyAnonymous: bool, nextIsAnonymous: bool): Decision = {
    if (currentlyAnonymous and not(nextIsAnonymous)) DisallowMutation
    else Allowed
  }

  pure def shouldNotifyPublished(wasPublished: bool, isPublished: bool): bool = {
    not(wasPublished) and isPublished
  }

  pure def isVisibleInMyResponses(q: Questionnaire, r: Response, user: str): bool = {
    not(q.isDeleted) and not(r.isDeleted) and isOwner(r, user) and (q.isPublished or isAdmin(q, user))
  }

  pure def isRemindEnabledForUser(q: Questionnaire, user: str): bool = {
    if (q.remindDisabledUsers.contains(user)) false
    else if (q.remindEnabledUsers.contains(user)) true
    else isTarget(q, user)
  }

  pure def expandedTargetUsers(targets: Set[str], allMembers: Set[str]): Set[str] = {
    if (targets.contains(AllMentionUser))
      allMembers.union(targets.exclude(Set(AllMentionUser)))
    else
      targets
  }

  // @traP が対象のときは実メンバーへ展開し、未回答かつ個別 OFF でないユーザーだけを残す。
  // "traP" 自体は実ユーザーではないため通知先には含めない。
  pure def reminderRecipients(
    q: Questionnaire,
    allMembers: Set[str],
    submittedUsers: Set[str]
  ): Set[str] = {
    if (q.isDeleted or not(q.isPublished) or not(q.hasDueDate) or q.isDueOver) Set()
    else expandedTargetUsers(q.targets, allMembers)
      .union(q.remindEnabledUsers)
      .exclude(Set(AllMentionUser))
      .exclude(q.remindDisabledUsers)
      .exclude(submittedUsers)
  }

  pure def shouldNotifyReminder(recipients: Set[str]): bool = {
    recipients.size() > 0
  }

  pure val publishedQuestionnaire: Questionnaire = {
    isDeleted: false,
    isPublished: true,
    isAnonymous: false,
    isDuplicateAnswerAllowed: true,
    hasDueDate: true,
    isDueOver: false,
    responseViewableBy: Respondents,
    admins: Set("admin"),
    targets: Set("target"),
    remindEnabledUsers: Set(),
    remindDisabledUsers: Set(),
  }

  pure val draftQuestionnaire: Questionnaire = {
    ...publishedQuestionnaire,
    isPublished: false,
  }

  pure val allMentionQuestionnaire: Questionnaire = {
    ...publishedQuestionnaire,
    targets: Set(AllMentionUser),
  }

  run authorizationPolicyTest = {
    val overdueQ: Questionnaire = { ...publishedQuestionnaire, isDueOver: true }
    val singleAnswerQ: Questionnaire = { ...publishedQuestionnaire, isDuplicateAnswerAllowed: false }
    val myDraft: Response = { questionnaireId: 1, respondent: "target", isDraft: true, isDeleted: false }
    val othersDraft: Response = { questionnaireId: 1, respondent: "other", isDraft: true, isDeleted: false }
    all {
      authorizeQuestionnaireRead(draftQuestionnaire, "target") == Forbidden,
      authorizeQuestionnaireRead(draftQuestionnaire, "admin") == Allowed,
      authorizeResultRead(publishedQuestionnaire, "target", true) == Allowed,
      authorizeResultRead(publishedQuestionnaire, "target", false) == Forbidden,
      authorizeResponseRead(draftQuestionnaire, myDraft, "target", false) == Forbidden,
      authorizeResponseRead(publishedQuestionnaire, othersDraft, "admin", false) == NotFound,
      authorizeResponseCreate(draftQuestionnaire, "admin", false) == RejectUnpublishedOrOverdue,
      authorizeResponseCreate(draftQuestionnaire, "target", false) == Forbidden,
      authorizeResponseCreate(overdueQ, "admin", false) == RejectUnpublishedOrOverdue,
      authorizeResponseCreate(singleAnswerQ, "target", true) == DuplicateResponse,
      authorizeResponseCreate(singleAnswerQ, "target", false) == Created,
      authorizeResponseMutation(draftQuestionnaire, myDraft, "target") == Forbidden,
      authorizeResponseMutation(draftQuestionnaire, { ...myDraft, respondent: "admin" }, "admin") == DisallowMutation,
      authorizeResponseMutation(overdueQ, myDraft, "target") == DisallowMutation,
    }
  }

  run allMentionAndReminderPolicyTest = {
    val allMembers: Set[str] = Set("admin", "target", "other")
    val qWithOverrides: Questionnaire = {
      ...allMentionQuestionnaire,
      remindDisabledUsers: Set("target"),
      remindEnabledUsers: Set("guest"),
    }
    val recs = reminderRecipients(qWithOverrides, allMembers, Set("admin"))
    all {
      validateAdministrators(Set(AllMentionUser)) == InvalidAdministrator,
      validateAdministrators(Set("admin", AllMentionUser)) == InvalidAdministrator,
      validateAdministrators(Set()) == InvalidAdministrator,
      validateAdministrators(Set("admin")) == Allowed,
      isTarget(allMentionQuestionnaire, "other"),
      isRemindEnabledForUser(allMentionQuestionnaire, "other"),
      not(isRemindEnabledForUser(qWithOverrides, "target")),
      recs == Set("other", "guest"),
      not(recs.contains(AllMentionUser)),
      shouldNotifyReminder(recs),
      not(shouldNotifyReminder(reminderRecipients(allMentionQuestionnaire, allMembers, allMembers))),
      not(shouldNotifyReminder(reminderRecipients({ ...allMentionQuestionnaire, isPublished: false }, allMembers, Set()))),
      not(shouldNotifyReminder(reminderRecipients({ ...allMentionQuestionnaire, isDueOver: true }, allMembers, Set()))),
    }
  }
}
