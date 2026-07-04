# OpenIM Client API Dev Hub
This document is the client integration map for the REST API and WebSocket gateway exposed by this `open-im-server` checkout. It is written for mobile, web, desktop, and backend integrators who need to know where to connect, which token/header values are required, which JSON body to send, and which response shape to expect.

Source of truth in this repo:

- REST routes: `internal/api/router.go`
- REST handler adapters: `internal/api/*.go`
- WebSocket gateway: `internal/msggateway/*.go`
- Request and response schemas: `github.com/openimsdk/protocol v0.0.73-alpha.19` plus local `pkg/apistruct`

## Services and base URLs

| Service | Default address | Purpose |
| --- | --- | --- |
| REST API | `http://<host>:10002` | Login/token, user, friend, group, message, conversation, object upload, config, statistics, discovery |
| WebSocket | `ws://<host>:10001/` | Realtime message sync, online push, kick notification, online status subscription |

The default REST port comes from `config/openim-api.yml`. The default WebSocket port comes from `config/openim-msggateway.yml`.

Use `https://` and `wss://` when a proxy or load balancer terminates TLS in front of OpenIM.

## REST conventions

### Headers

All REST requests should send:

```http
Content-Type: application/json
operationID: <unique request id>
```

Most `POST` routes also require:

```http
token: <OpenIM token>
```

The token whitelist is:

- `POST /auth/get_admin_token`
- `POST /auth/parse_token`

Every other `POST` route goes through token parsing. Admin-only routes also check that the token user ID is configured as an IM admin user.

### Response envelope

Most REST routes return HTTP `200` with this JSON envelope:

```json
{
  "errCode": 0,
  "errMsg": "",
  "errDlt": "",
  "data": {}
}
```

| Field | Type | Description |
| --- | --- | --- |
| `errCode` | number | `0` means success. Non-zero means application error. |
| `errMsg` | string | Short error message. |
| `errDlt` | string | Detailed error text, usually useful for logs/debugging. |
| `data` | any | Endpoint-specific response payload. Omitted for empty responses. |

Some browser/support endpoints intentionally return redirects or Prometheus discovery JSON instead of this envelope. Those are called out in the endpoint tables.

### Schema notation

In the endpoint tables:

- `auth.*`, `user.*`, `relation.*`, `group.*`, `conversation.*`, `msg.*`, `third.*`, `msggateway.*`, `sdkws.*`, and `jssdk.*` refer to protobuf JSON messages in `github.com/openimsdk/protocol`.
- `apistruct.*` refers to local JSON structs in `pkg/apistruct`.
- `inline` means the request is a small struct declared directly in the handler.
- `none` means send `{}` or no useful request body, depending on your HTTP client.

For protobuf-backed REST APIs, send JSON using the protobuf JSON field names shown in the `.proto` files.

## Recommended client flow

1. Your trusted backend or admin tool calls `POST /auth/get_admin_token`.
2. Create users with `POST /user/user_register`.
3. For each app login, call `POST /auth/get_user_token` with the user ID and platform ID.
4. App clients use that token as the `token` HTTP header for REST requests.
5. App clients open the WebSocket using the same token, `sendID`, `platformID`, and `operationID`.
6. Send normal chat messages through the WebSocket gateway or through admin REST message endpoints when the sender is a system/admin actor.

## Key examples

### Get admin token

```http
POST /auth/get_admin_token HTTP/1.1
Content-Type: application/json
operationID: op-admin-login-001
```

```json
{
  "secret": "<admin-secret>",
  "userID": "openIMAdmin"
}
```

Response `data`: `auth.getAdminTokenResp`

```json
{
  "errCode": 0,
  "data": {
    "token": "<admin-token>",
    "expireTimeSeconds": 1710000000
  }
}
```

### Register users

```http
POST /user/user_register HTTP/1.1
Content-Type: application/json
operationID: op-register-001
token: <admin-token>
```

Request `user.userRegisterReq`:

```json
{
  "users": [
    {
      "userID": "u1001",
      "nickname": "Alice",
      "faceURL": "https://example.com/a.png"
    }
  ]
}
```

### Get user token

```http
POST /auth/get_user_token HTTP/1.1
Content-Type: application/json
operationID: op-user-token-001
token: <admin-token>
```

Request `auth.getUserTokenReq`:

```json
{
  "userID": "u1001",
  "platformID": 5
}
```

Platform IDs:

| ID | Platform |
| --- | --- |
| `1` | iOS |
| `2` | Android |
| `3` | Windows |
| `4` | macOS |
| `5` | Web |
| `6` | MiniWeb |
| `7` | Linux |
| `8` | Android Pad |
| `9` | iPad |
| `10` | Admin |
| `11` | HarmonyOS |
| `12` | Bot |

### Admin send message through REST

`POST /msg/send_msg` is admin-only. It accepts local schema `apistruct.SendMsgReq`:

```json
{
  "sendID": "openIMAdmin",
  "recvID": "u1001",
  "senderNickname": "System",
  "senderPlatformID": 10,
  "contentType": 101,
  "sessionType": 1,
  "content": {
    "content": "Welcome to OpenIM"
  },
  "isOnlineOnly": false,
  "notOfflinePush": false,
  "ex": ""
}
```

Response `data`: `apistruct.SendMsgResp`.

Common message content types used by this handler:

| Content type | Body object |
| --- | --- |
| `101` text | `{ "content": "hello" }` |
| picture | `PictureElem` |
| voice | `SoundElem` |
| video | `VideoElem` |
| file | `FileElem` |
| at text | `AtElem` |
| custom | `CustomElem` |
| markdown | `MarkdownTextElem` |
| quote | `QuoteElem` |
| OA notification | `OANotificationElem` |

Use the numeric constants from the OpenIM SDK/protocol package used by your client.

## REST endpoint catalog

### Auth

| Method | Path | Purpose | Request schema | Response `data` schema | Notes |
| --- | --- | --- | --- | --- | --- |
| `POST` | `/auth/get_admin_token` | Get an admin token. | `auth.getAdminTokenReq` | `auth.getAdminTokenResp` | Token whitelist. |
| `POST` | `/auth/get_user_token` | Get a user token for a platform. | `auth.getUserTokenReq` | `auth.getUserTokenResp` | Requires token header. Usually called by trusted backend/admin. |
| `POST` | `/auth/parse_token` | Validate/parse a token. | `auth.parseTokenReq` | `auth.parseTokenResp` | Token whitelist. |
| `POST` | `/auth/force_logout` | Force token/session logout. | `auth.forceLogoutReq` | `auth.forceLogoutResp` | Requires token header. |

### User

| Method | Path | Purpose | Request schema | Response `data` schema |
| --- | --- | --- | --- | --- |
| `POST` | `/user/user_register` | Register one or more users. | `user.userRegisterReq` | `user.userRegisterResp` |
| `POST` | `/user/update_user_info` | Update user profile. Deprecated; use `/user/update_user_info_ex`. | `user.updateUserInfoReq` | `user.updateUserInfoResp` |
| `POST` | `/user/update_user_info_ex` | Patch user profile fields. | `user.updateUserInfoExReq` | `user.updateUserInfoExResp` |
| `POST` | `/user/set_global_msg_recv_opt` | Set global receive-message option. | `user.setGlobalRecvMessageOptReq` | `user.setGlobalRecvMessageOptResp` |
| `POST` | `/user/get_users_info` | Get public profile info for user IDs. | `user.getDesignateUsersReq` | `user.getDesignateUsersResp` |
| `POST` | `/user/get_all_users_uid` | List all user IDs. | `user.getAllUserIDReq` | `user.getAllUserIDResp` |
| `POST` | `/user/account_check` | Check whether user IDs exist. | `user.accountCheckReq` | `user.accountCheckResp` |
| `POST` | `/user/get_users` | Paginated user query. | `user.getPaginationUsersReq` | `user.getPaginationUsersResp` |
| `POST` | `/user/get_users_online_status` | Get online/offline status. | `msggateway.GetUsersOnlineStatusReq` | `[]msggateway.GetUsersOnlineStatusResp_SuccessResult` |
| `POST` | `/user/get_users_online_token_detail` | Get online token details per platform. | `msggateway.GetUsersOnlineStatusReq` | `[]msggateway.SingleDetail` |
| `POST` | `/user/subscribe_users_status` | Subscribe or cancel user status changes. | `user.subscribeOrCancelUsersStatusReq` | `user.subscribeOrCancelUsersStatusResp` |
| `POST` | `/user/get_users_status` | Get user status records. | `user.getUserStatusReq` | `user.getUserStatusResp` |
| `POST` | `/user/get_subscribe_users_status` | Get statuses for subscribed users. | `user.getSubscribeUsersStatusReq` | `user.getSubscribeUsersStatusResp` |
| `POST` | `/user/process_user_command_add` | Add a user command/config entry. | `user.processUserCommandAddReq` | `user.processUserCommandAddResp` |
| `POST` | `/user/process_user_command_delete` | Delete a user command/config entry. | `user.processUserCommandDeleteReq` | `user.processUserCommandDeleteResp` |
| `POST` | `/user/process_user_command_update` | Update a user command/config entry. | `user.processUserCommandUpdateReq` | `user.processUserCommandUpdateResp` |
| `POST` | `/user/process_user_command_get` | Get one user command/config entry. | `user.processUserCommandGetReq` | `user.processUserCommandGetResp` |
| `POST` | `/user/process_user_command_get_all` | Get all user command/config entries. | `user.processUserCommandGetAllReq` | `user.processUserCommandGetAllResp` |
| `POST` | `/user/add_notification_account` | Add notification/system account. | `user.addNotificationAccountReq` | `user.addNotificationAccountResp` |
| `POST` | `/user/update_notification_account` | Update notification account. | `user.updateNotificationAccountInfoReq` | `user.updateNotificationAccountInfoResp` |
| `POST` | `/user/search_notification_account` | Search notification accounts. | `user.searchNotificationAccountReq` | `user.searchNotificationAccountResp` |
| `POST` | `/user/get_user_client_config` | Get user client config. | `user.getUserClientConfigReq` | `user.getUserClientConfigResp` |
| `POST` | `/user/set_user_client_config` | Set user client config. | `user.setUserClientConfigReq` | `user.setUserClientConfigResp` |
| `POST` | `/user/del_user_client_config` | Delete user client config. | `user.delUserClientConfigReq` | `user.delUserClientConfigResp` |
| `POST` | `/user/page_user_client_config` | Page through user client config. | `user.pageUserClientConfigReq` | `user.pageUserClientConfigResp` |

### Friend and blacklist

| Method | Path | Purpose | Request schema | Response `data` schema |
| --- | --- | --- | --- | --- |
| `POST` | `/friend/add_friend` | Apply to add a friend. | `relation.applyToAddFriendReq` | `relation.applyToAddFriendResp` |
| `POST` | `/friend/add_friend_response` | Accept/reject friend application. | `relation.respondFriendApplyReq` | `relation.respondFriendApplyResp` |
| `POST` | `/friend/delete_friend` | Delete a friend. | `relation.deleteFriendReq` | `relation.deleteFriendResp` |
| `POST` | `/friend/get_friend_apply_list` | Page received friend applications. | `relation.getPaginationFriendsApplyToReq` | `relation.getPaginationFriendsApplyToResp` |
| `POST` | `/friend/get_designated_friend_apply` | Get specific friend applications. | `relation.getDesignatedFriendsApplyReq` | `relation.getDesignatedFriendsApplyResp` |
| `POST` | `/friend/get_self_friend_apply_list` | Page applications sent by current user. | `relation.getPaginationFriendsApplyFromReq` | `relation.getPaginationFriendsApplyFromResp` |
| `POST` | `/friend/get_friend_list` | Page friend list. | `relation.getPaginationFriendsReq` | `relation.getPaginationFriendsResp` |
| `POST` | `/friend/get_designated_friends` | Get specific friends. | `relation.getDesignatedFriendsReq` | `relation.getDesignatedFriendsResp` |
| `POST` | `/friend/set_friend_remark` | Set friend remark. | `relation.setFriendRemarkReq` | `relation.setFriendRemarkResp` |
| `POST` | `/friend/add_black` | Add a user to blacklist. | `relation.addBlackReq` | `relation.addBlackResp` |
| `POST` | `/friend/get_black_list` | Page blacklist. | `relation.getPaginationBlacksReq` | `relation.getPaginationBlacksResp` |
| `POST` | `/friend/get_specified_blacks` | Get specific blacklist entries. | `relation.GetSpecifiedBlacksReq` | `relation.GetSpecifiedBlacksResp` |
| `POST` | `/friend/remove_black` | Remove a blacklist entry. | `relation.removeBlackReq` | `relation.removeBlackResp` |
| `POST` | `/friend/get_incremental_blacks` | Incremental blacklist sync. | `relation.getIncrementalBlacksReq` | `relation.getIncrementalBlacksResp` |
| `POST` | `/friend/import_friend` | Import friend relationships. | `relation.importFriendReq` | `relation.importFriendResp` |
| `POST` | `/friend/is_friend` | Check friend relationship. | `relation.isFriendReq` | `relation.isFriendResp` |
| `POST` | `/friend/get_friend_id` | Get friend user IDs. | `relation.getFriendIDsReq` | `relation.getFriendIDsResp` |
| `POST` | `/friend/get_specified_friends_info` | Get friend info for specific users. | `relation.getSpecifiedFriendsInfoReq` | `relation.getSpecifiedFriendsInfoResp` |
| `POST` | `/friend/update_friends` | Batch update friend metadata. | `relation.updateFriendsReq` | `relation.updateFriendsResp` |
| `POST` | `/friend/get_incremental_friends` | Incremental friend sync. | `relation.getIncrementalFriendsReq` | `relation.getIncrementalFriendsResp` |
| `POST` | `/friend/get_full_friend_user_ids` | Full friend ID sync. | `relation.getFullFriendUserIDsReq` | `relation.getFullFriendUserIDsResp` |
| `POST` | `/friend/get_self_unhandled_apply_count` | Count unhandled friend requests. | `relation.getSelfUnhandledApplyCountReq` | `relation.getSelfUnhandledApplyCountResp` |

### Group

| Method | Path | Purpose | Request schema | Response `data` schema |
| --- | --- | --- | --- | --- |
| `POST` | `/group/create_group` | Create a group. | `group.CreateGroupReq` | `group.CreateGroupResp` |
| `POST` | `/group/set_group_info` | Update group info. | `group.SetGroupInfoReq` | `group.SetGroupInfoResp` |
| `POST` | `/group/set_group_info_ex` | Patch group info fields. | `group.SetGroupInfoExReq` | `group.SetGroupInfoExResp` |
| `POST` | `/group/join_group` | Apply/join a group. | `group.JoinGroupReq` | `group.JoinGroupResp` |
| `POST` | `/group/quit_group` | Leave a group. | `group.QuitGroupReq` | `group.QuitGroupResp` |
| `POST` | `/group/group_application_response` | Accept/reject group application. | `group.GroupApplicationResponseReq` | `group.GroupApplicationResponseResp` |
| `POST` | `/group/transfer_group` | Transfer group ownership. | `group.TransferGroupOwnerReq` | `group.TransferGroupOwnerResp` |
| `POST` | `/group/get_recv_group_applicationList` | Get received group applications. | `group.GetGroupApplicationListReq` | `group.GetGroupApplicationListResp` |
| `POST` | `/group/get_user_req_group_applicationList` | Get group applications submitted by a user. | `group.GetUserReqApplicationListReq` | `group.GetUserReqApplicationListResp` |
| `POST` | `/group/get_group_users_req_application_list` | Get group user application list. | `group.getGroupUsersReqApplicationListReq` | `group.getGroupUsersReqApplicationListResp` |
| `POST` | `/group/get_specified_user_group_request_info` | Get specific group request info. | `group.GetSpecifiedUserGroupRequestInfoReq` | `group.GetSpecifiedUserGroupRequestInfoResp` |
| `POST` | `/group/get_groups_info` | Get group info by IDs. | `group.GetGroupsInfoReq` | `group.GetGroupsInfoResp` |
| `POST` | `/group/kick_group` | Kick members from group. | `group.KickGroupMemberReq` | `group.KickGroupMemberResp` |
| `POST` | `/group/get_group_members_info` | Get specific group member info. | `group.GetGroupMembersInfoReq` | `group.GetGroupMembersInfoResp` |
| `POST` | `/group/get_group_member_list` | Page group members. | `group.GetGroupMemberListReq` | `group.GetGroupMemberListResp` |
| `POST` | `/group/invite_user_to_group` | Invite users to a group. | `group.InviteUserToGroupReq` | `group.InviteUserToGroupResp` |
| `POST` | `/group/get_joined_group_list` | List groups a user joined. | `group.GetJoinedGroupListReq` | `group.GetJoinedGroupListResp` |
| `POST` | `/group/dismiss_group` | Dismiss a group. | `group.DismissGroupReq` | `group.DismissGroupResp` |
| `POST` | `/group/mute_group_member` | Mute one group member. | `group.MuteGroupMemberReq` | `group.MuteGroupMemberResp` |
| `POST` | `/group/cancel_mute_group_member` | Cancel member mute. | `group.CancelMuteGroupMemberReq` | `group.CancelMuteGroupMemberResp` |
| `POST` | `/group/mute_group` | Mute the whole group. | `group.MuteGroupReq` | `group.MuteGroupResp` |
| `POST` | `/group/cancel_mute_group` | Cancel group mute. | `group.CancelMuteGroupReq` | `group.CancelMuteGroupResp` |
| `POST` | `/group/set_group_member_info` | Update group member info. | `group.SetGroupMemberInfoReq` | `group.SetGroupMemberInfoResp` |
| `POST` | `/group/get_group_abstract_info` | Get compact group summary. | `group.GetGroupAbstractInfoReq` | `group.GetGroupAbstractInfoResp` |
| `POST` | `/group/get_groups` | Admin/CMS group query. | `group.GetGroupsReq` | `group.GetGroupsResp` |
| `POST` | `/group/get_group_member_user_id` | Get member user IDs. | `group.GetGroupMemberUserIDsReq` | `group.GetGroupMemberUserIDsResp` |
| `POST` | `/group/get_incremental_join_groups` | Incremental joined-group sync. | `group.getIncrementalJoinGroupReq` | `group.getIncrementalJoinGroupResp` |
| `POST` | `/group/get_incremental_group_members` | Incremental group-member sync. | `group.getIncrementalGroupMemberReq` | `group.getIncrementalGroupMemberResp` |
| `POST` | `/group/get_incremental_group_members_batch` | Batch incremental member sync. | `group.BatchGetIncrementalGroupMemberReq` | `group.BatchGetIncrementalGroupMemberResp` |
| `POST` | `/group/get_full_group_member_user_ids` | Full group-member ID sync. | `group.GetFullGroupMemberUserIDsReq` | `group.GetFullGroupMemberUserIDsResp` |
| `POST` | `/group/get_full_join_group_ids` | Full joined-group ID sync. | `group.GetFullJoinGroupIDsReq` | `group.GetFullJoinGroupIDsResp` |
| `POST` | `/group/get_group_application_unhandled_count` | Count unhandled group applications. | `group.GetGroupApplicationUnhandledCountReq` | `group.GetGroupApplicationUnhandledCountResp` |

### Message

| Method | Path | Purpose | Request schema | Response `data` schema | Notes |
| --- | --- | --- | --- | --- | --- |
| `POST` | `/msg/newest_seq` | Get max/newest sequence info. | `sdkws.GetMaxSeqReq` | `sdkws.GetMaxSeqResp` |  |
| `POST` | `/msg/search_msg` | Search messages. | `msg.SearchMessageReq` | `msg.SearchMessageResp` |  |
| `POST` | `/msg/send_msg` | Admin send message. | `apistruct.SendMsgReq` | `apistruct.SendMsgResp` | Admin-only. |
| `POST` | `/msg/send_business_notification` | Admin send business notification. | `inline` | `apistruct.SendMsgResp` | Admin-only. |
| `POST` | `/msg/pull_msg_by_seq` | Pull messages by sequence. | `sdkws.PullMessageBySeqsReq` | `sdkws.PullMessageBySeqsResp` |  |
| `POST` | `/msg/revoke_msg` | Revoke a message. | `msg.RevokeMsgReq` | `msg.RevokeMsgResp` |  |
| `POST` | `/msg/mark_msgs_as_read` | Mark specific messages read. | `msg.MarkMsgsAsReadReq` | `msg.MarkMsgsAsReadResp` |  |
| `POST` | `/msg/mark_conversation_as_read` | Mark a conversation read. | `msg.MarkConversationAsReadReq` | `msg.MarkConversationAsReadResp` |  |
| `POST` | `/msg/get_conversations_has_read_and_max_seq` | Get read/max seq by conversation. | `msg.GetConversationsHasReadAndMaxSeqReq` | `msg.GetConversationsHasReadAndMaxSeqResp` |  |
| `POST` | `/msg/set_conversation_has_read_seq` | Set read sequence. | `msg.SetConversationHasReadSeqReq` | `msg.SetConversationHasReadSeqResp` |  |
| `POST` | `/msg/clear_conversation_msg` | Clear messages in conversations. | `msg.ClearConversationsMsgReq` | `msg.ClearConversationsMsgResp` |  |
| `POST` | `/msg/user_clear_all_msg` | Clear all user messages. | `msg.UserClearAllMsgReq` | `msg.UserClearAllMsgResp` |  |
| `POST` | `/msg/delete_msgs` | Soft-delete messages. | `msg.DeleteMsgsReq` | `msg.DeleteMsgsResp` |  |
| `POST` | `/msg/delete_msg_phsical_by_seq` | Physically delete by seq. | `msg.DeleteMsgPhysicalBySeqReq` | `msg.DeleteMsgPhysicalBySeqResp` | Route spelling is `phsical` in code. |
| `POST` | `/msg/delete_msg_physical` | Physically delete messages. | `msg.DeleteMsgPhysicalReq` | `msg.DeleteMsgPhysicalResp` |  |
| `POST` | `/msg/batch_send_msg` | Admin batch send to users. | `apistruct.BatchSendMsgReq` | `apistruct.BatchSendMsgResp` | Admin-only. |
| `POST` | `/msg/send_simple_msg` | Send markdown simple message using signed query key. | `apistruct.SendSingleMsgReq` | `apistruct.SendMsgResp` | Requires query `key=<base64url KeyMsgData>`. |
| `POST` | `/msg/check_msg_is_send_success` | Check async send status. | `msg.GetSendMsgStatusReq` | `msg.GetSendMsgStatusResp` |  |
| `POST` | `/msg/get_server_time` | Get server time. | `msg.GetServerTimeReq` | `msg.GetServerTimeResp` |  |

`/msg/send_business_notification` request:

```json
{
  "key": "order_status",
  "data": "{\"id\":\"123\",\"status\":\"paid\"}",
  "sendUserID": "openIMAdmin",
  "recvUserID": "u1001",
  "recvGroupID": "",
  "sendMsg": true,
  "reliabilityLevel": 1
}
```

Set exactly one of `recvUserID` or `recvGroupID`.

### Conversation

| Method | Path | Purpose | Request schema | Response `data` schema |
| --- | --- | --- | --- | --- |
| `POST` | `/conversation/get_sorted_conversation_list` | Get sorted conversation list. | `conversation.GetSortedConversationListReq` | `conversation.GetSortedConversationListResp` |
| `POST` | `/conversation/get_all_conversations` | Get all conversations for owner. | `conversation.GetAllConversationsReq` | `conversation.GetAllConversationsResp` |
| `POST` | `/conversation/get_conversation` | Get one conversation. | `conversation.GetConversationReq` | `conversation.GetConversationResp` |
| `POST` | `/conversation/get_conversations` | Get conversations by IDs. | `conversation.GetConversationsReq` | `conversation.GetConversationsResp` |
| `POST` | `/conversation/set_conversations` | Set multiple conversation records. | `conversation.SetConversationsReq` | `conversation.SetConversationsResp` |
| `POST` | `/conversation/get_full_conversation_ids` | Full conversation ID sync. | `conversation.GetFullOwnerConversationIDsReq` | `conversation.GetFullOwnerConversationIDsResp` |
| `POST` | `/conversation/get_incremental_conversations` | Incremental conversation sync. | `conversation.GetIncrementalConversationReq` | `conversation.GetIncrementalConversationResp` |
| `POST` | `/conversation/get_owner_conversation` | Get owner conversation details. | `conversation.GetOwnerConversationReq` | `conversation.GetOwnerConversationResp` |
| `POST` | `/conversation/get_not_notify_conversation_ids` | Get no-notification conversation IDs. | `conversation.GetNotNotifyConversationIDsReq` | `conversation.GetNotNotifyConversationIDsResp` |
| `POST` | `/conversation/get_pinned_conversation_ids` | Get pinned conversation IDs. | `conversation.GetPinnedConversationIDsReq` | `conversation.GetPinnedConversationIDsResp` |
| `POST` | `/conversation/delete_conversations` | Delete conversation records. | `conversation.DeleteConversationsReq` | `conversation.DeleteConversationsResp` |
| `POST` | `/conversation/update_conversations_by_user` | Batch update conversations for a user. | `conversation.UpdateConversationsByUserReq` | `conversation.UpdateConversationsByUserResp` |

### Third service, object upload, and logs

| Method | Path | Purpose | Request schema | Response `data` schema | Notes |
| --- | --- | --- | --- | --- | --- |
| `GET` | `/third/prometheus` | Redirect to Grafana URL. | none | redirect | Not response-envelope JSON. |
| `POST` | `/third/fcm_update_token` | Update FCM push token. | `third.FcmUpdateTokenReq` | `third.FcmUpdateTokenResp` |  |
| `POST` | `/third/set_app_badge` | Set app badge count. | `third.SetAppBadgeReq` | `third.SetAppBadgeResp` |  |
| `POST` | `/third/logs/upload` | Upload client logs metadata. | `third.UploadLogsReq` | `third.UploadLogsResp` |  |
| `POST` | `/third/logs/delete` | Delete uploaded logs. | `third.DeleteLogsReq` | `third.DeleteLogsResp` |  |
| `POST` | `/third/logs/search` | Search uploaded logs. | `third.SearchLogsReq` | `third.SearchLogsResp` |  |
| `POST` | `/object/part_limit` | Get multipart upload part limit. | `third.PartLimitReq` | `third.PartLimitResp` |  |
| `POST` | `/object/part_size` | Get suggested multipart part size. | `third.PartSizeReq` | `third.PartSizeResp` |  |
| `POST` | `/object/initiate_multipart_upload` | Start multipart upload. | `third.InitiateMultipartUploadReq` | `third.InitiateMultipartUploadResp` | Server fills `urlPrefix`. |
| `POST` | `/object/auth_sign` | Get upload auth signature. | `third.AuthSignReq` | `third.AuthSignResp` |  |
| `POST` | `/object/complete_multipart_upload` | Complete multipart upload. | `third.CompleteMultipartUploadReq` | `third.CompleteMultipartUploadResp` | Server fills `urlPrefix`. |
| `POST` | `/object/access_url` | Get object access URL. | `third.AccessURLReq` | `third.AccessURLResp` |  |
| `POST` | `/object/initiate_form_data` | Start form-data upload. | `third.InitiateFormDataReq` | `third.InitiateFormDataResp` |  |
| `POST` | `/object/complete_form_data` | Complete form-data upload. | `third.CompleteFormDataReq` | `third.CompleteFormDataResp` | Server fills `urlPrefix`. |
| `GET` | `/object/*name` | Redirect to object access URL. | path `name`, optional query `operationID` | redirect | Returns 302, 400, 404, or 500 text, not envelope JSON. |

When the client sends header `X-Request-Api`, object upload responses use it to build public object URLs.

### Statistics and JS SDK helpers

| Method | Path | Purpose | Request schema | Response `data` schema |
| --- | --- | --- | --- | --- |
| `POST` | `/statistics/user/register` | Count registered users. | `user.userRegisterCountReq` | `user.userRegisterCountResp` |
| `POST` | `/statistics/user/active` | Count active users. | `msg.GetActiveUserReq` | `msg.GetActiveUserResp` |
| `POST` | `/statistics/group/create` | Count created groups. | `group.GroupCreateCountReq` | `group.GroupCreateCountResp` |
| `POST` | `/statistics/group/active` | Count active groups. | `msg.GetActiveGroupReq` | `msg.GetActiveGroupResp` |
| `POST` | `/jssdk/get_conversations` | JS-oriented conversation list with last messages. | `jssdk.GetConversationsReq` | `jssdk.GetConversationsResp` |
| `POST` | `/jssdk/get_active_conversations` | JS-oriented active conversation list. | `jssdk.GetActiveConversationsReq` | `jssdk.GetActiveConversationsResp` |

The JS SDK helpers set `ownerUserID` from the token user, so web clients do not need to trust a user ID from the browser body for ownership.

### Prometheus discovery

These endpoints are mainly for Prometheus service discovery. They return `[]prommetrics.RespTarget` JSON directly, not the common REST envelope.

| Method | Path | Purpose |
| --- | --- | --- |
| `GET` | `/prometheus_discovery/api` | API targets |
| `GET` | `/prometheus_discovery/user` | User RPC targets |
| `GET` | `/prometheus_discovery/group` | Group RPC targets |
| `GET` | `/prometheus_discovery/msg` | Message RPC targets |
| `GET` | `/prometheus_discovery/friend` | Friend RPC targets |
| `GET` | `/prometheus_discovery/conversation` | Conversation RPC targets |
| `GET` | `/prometheus_discovery/third` | Third RPC targets |
| `GET` | `/prometheus_discovery/auth` | Auth RPC targets |
| `GET` | `/prometheus_discovery/push` | Push RPC targets |
| `GET` | `/prometheus_discovery/msg_gateway` | Message gateway targets |
| `GET` | `/prometheus_discovery/msg_transfer` | Message transfer targets |

### Runtime config manager

These endpoints are admin-only. Mutating endpoints only work when discovery/config center is backed by etcd.

| Method | Path | Purpose | Request schema | Response `data` schema |
| --- | --- | --- | --- | --- |
| `POST` | `/config/get_config_list` | List config names and runtime metadata. | none | `apistruct.GetConfigListResp` |
| `POST` | `/config/get_config` | Get one config as JSON string. | `apistruct.GetConfigReq` | `string` |
| `POST` | `/config/set_config` | Replace one config. | `apistruct.SetConfigReq` | none |
| `POST` | `/config/reset_config` | Reset configs from local files into etcd. | none | none |
| `POST` | `/config/set_enable_config_manager` | Enable/disable config manager. | `apistruct.SetEnableConfigManagerReq` | none |
| `POST` | `/config/get_enable_config_manager` | Read config manager enable flag. | none | `apistruct.GetEnableConfigManagerResp` |
| `POST` | `/restart` | Publish restart signal through etcd. | none | none |

`apistruct.SetConfigReq.data` is a JSON string containing the complete config body for `configName`.

## WebSocket gateway

### Connect URL

```text
ws://<host>:10001/?sendID=<userID>&token=<token>&platformID=<platformID>&operationID=<operationID>&isBackground=false&sdkType=js&isMsgResp=true
```

Required query parameters:

| Parameter | Type | Description |
| --- | --- | --- |
| `sendID` | string | Current OpenIM user ID. Must match the token subject. |
| `token` | string | Token from `/auth/get_user_token`. |
| `platformID` | number | Platform ID. Must match the token platform. |
| `operationID` | string | Unique trace/request ID. |
| `isBackground` | bool | Required by current parser; use `false` for foreground clients. |

Optional query parameters:

| Parameter | Description |
| --- | --- |
| `compression=gzip` | Enables gzip compression for gateway packets. |
| `sdkType=go` | Use Go SDK gob packet encoding. Default. |
| `sdkType=js` | Use JSON packet encoding. Recommended for browser/web clients. |
| `sdkVersion=<version>` | Client SDK version recorded in gateway context. |
| `isMsgResp=true` | Ask the server to send success/error replies for client requests. |
| `v=<base64url-json>` | Alternative to query params. Encodes `UserConnContextInfo`. |

On successful upgrade the server writes a text message:

```json
{
  "errCode": 0,
  "errMsg": "",
  "errDlt": ""
}
```

On failed auth/argument validation the server writes an error response and closes the connection.

### Packet envelope

For `sdkType=js`, send a JSON message:

```json
{
  "reqIdentifier": 1003,
  "token": "<token>",
  "sendID": "u1001",
  "operationID": "op-ws-001",
  "msgIncr": "1",
  "data": "<protobuf bytes as base64 in JSON encoding>"
}
```

The gateway `data` field is a `[]byte`; for browser clients this normally means the SDK handles encoding. If you implement the protocol directly, encode the inner request message exactly as the OpenIM protocol expects for the selected SDK mode.

Server response envelope:

```json
{
  "reqIdentifier": 1003,
  "msgIncr": "1",
  "operationID": "op-ws-001",
  "errCode": 0,
  "errMsg": "",
  "data": "<response bytes>"
}
```

For `sdkType=go`, the same `Req`/`Resp` structures are gob encoded.

### WebSocket operations

| Identifier | Direction | Purpose | `data` request schema | `data` response schema |
| --- | --- | --- | --- | --- |
| `1001` `WSGetNewestSeq` | client to server | Get newest/max sequence. | `sdkws.GetMaxSeqReq` | `sdkws.GetMaxSeqResp` |
| `1002` `WSPullMsgBySeqList` | client to server | Pull messages by sequence list. | `sdkws.PullMessageBySeqsReq` | `sdkws.PullMessageBySeqsResp` |
| `1003` `WSSendMsg` | client to server | Send normal message. | `sdkws.MsgData` | `msg.SendMsgResp` |
| `1004` `WSSendSignalMsg` | client to server | Send signaling message. | current handler calls `SendMsg` with nil request | `msg.SendMsgResp` |
| `1005` `WSPullMsg` | client to server | Pull specific sequence messages. | `msg.GetSeqMessageReq` | `msg.GetSeqMessageResp` |
| `1006` `WSGetConvMaxReadSeq` | client to server | Get conversation read/max sequence. | `msg.GetConversationsHasReadAndMaxSeqReq` | `msg.GetConversationsHasReadAndMaxSeqResp` |
| `1007` `WsPullConvLastMessage` | client to server | Pull latest valid message by conversation. | `msg.GetLastMessageReq` | `msg.GetLastMessageResp` |
| `2001` `WSPushMsg` | server to client | Server pushes new messages. | none | `sdkws.PushMessages` |
| `2002` `WSKickOnlineMsg` | server to client | User was kicked from this connection. | none | empty |
| `2003` `WsLogoutMsg` | client to server | Logout and remove push token. | `push.DelUserPushTokenReq` | `push.DelUserPushTokenResp` |
| `2004` `WsSetBackgroundStatus` | client to server | Mark app foreground/background. | `sdkws.SetAppBackgroundStatusReq` | empty |
| `2005` `WsSubUserOnlineStatus` | both | Subscribe/push user online status changes. | subscription request handled by gateway | online status payload |
| `3001` `WSDataError` | server to client | Data/protocol error. | none | error envelope |

The gateway also accepts text `"ping"` and returns text `"pong"`. It sends WebSocket ping frames periodically and expects pong frames from clients.

### WebSocket validation rules

- Connection `sendID`, `token`, `platformID`, and `operationID` are required.
- The token user ID must equal `sendID`.
- The token platform must equal `platformID`.
- Every client packet must include `reqIdentifier`, `sendID`, `operationID`, and `msgIncr`.
- Packet `sendID` must equal the connected user ID.
- Unknown `reqIdentifier` closes the client read loop with an error.

## Admin-only operations

These routes are protected by admin checks in addition to token parsing:

- `/msg/send_msg`
- `/msg/send_business_notification`
- `/msg/batch_send_msg`
- `/config/*`
- `/restart`

Use app/user clients for normal end-user operations and reserve these routes for trusted backend services.

## Integration notes

- Generate a unique `operationID` per REST request and WebSocket operation. It is propagated through logs and RPC metadata.
- Treat `errCode != 0` as a failed call even when HTTP status is `200`.
- Prefer official OpenIM SDKs for WebSocket packet encoding, message constants, and protobuf types. Direct WebSocket implementation is possible, but the binary `data` field must match OpenIM protocol encoding.
- For web/mobile uploads, use the `/object/*` multipart/form-data helper endpoints instead of sending large binaries through chat messages.
- Route and schema names in this document reflect the current checkout and `github.com/openimsdk/protocol v0.0.73-alpha.19`.
