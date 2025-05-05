import apiClient from '../client/api-client';
import type Response from '../client/response';
import { GetChatParticipantsRequestParams } from '../dtos/chat/request/chat-participants';
import { GetChatParticipantsResponse } from '../dtos/chat/response/chat-participants';

const getChatParticipants = async (
    params: GetChatParticipantsRequestParams
): Promise<Response<GetChatParticipantsResponse>> => {
    return apiClient.get<GetChatParticipantsResponse>(`/chats/${params.chatId}/participants`);
};

const chatService = {
    getChatParticipants
};

export default chatService;