import { UserSummary } from "$lib/models/chatModels";

export interface GetChatParticipantsResponse {
  participants: UserSummary[];
}