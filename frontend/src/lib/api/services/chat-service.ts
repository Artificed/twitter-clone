import apiClient from '../client/api-client';
import type Response from '../client/response';
import { GetChatParticipantsRequestParams } from '../dtos/chat/request/chat-participants';
import { GetChatParticipantsResponse } from '../dtos/chat/response/chat-participants';

const getChatParticipants = async (
    params: GetChatParticipantsRequestParams
): Promise<Response<GetChatParticipantsResponse>> => {
    return apiClient.get<GetChatParticipantsResponse>(`/chats/${params.chatId}/participants`);
};

async function uploadChatMedia(chatId: string, file: File): Promise<{ success: boolean; error?: string }> {
    const formData = new FormData();
    formData.append('mediaFile', file);

    try {
        const uploadUrl = `/chats/${chatId}/media`;

        const response = await apiClient.upload<{ messageId: string; mediaUrl: string }>( 
            uploadUrl, 
            formData
        );

        if (response.error || response.statusCode >= 400) {
            console.error('Upload failed:', response.statusCode, response.error);
            return { success: false, error: response.error || `HTTP error ${response.statusCode}` };
        }

        console.log('File upload initiated successfully via apiClient. Waiting for WebSocket message.');
        return { success: true };

    } catch (error: any) {
        console.error('Error uploading file via apiClient:', error);
        return { success: false, error: error.message || 'Network error or failed to reach server.' };
    }
}

const chatService = {
    getChatParticipants,
    uploadChatMedia
};

export default chatService;