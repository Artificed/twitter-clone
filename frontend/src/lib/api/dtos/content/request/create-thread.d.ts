export interface MediaInputDTO {
  media_url: string;
  media_type: "Image" | "GIF" | "Video";
}

export interface PollOptionInputDTO {
  option_text: string;
}

export interface PollInputDTO {
  duration_minutes: number;
  options: PollOptionInputDTO[];
}

export interface CreateThreadRequest {
  content: string;
  reply_permission: 'Everyone' | 'Following' | 'Verified';
  scheduled_post_time?: string;
  community_id?: string;
  medias?: MediaInputDTO[]; 
  category_ids?: string[];
  poll?: PollInputDTO;
}

export interface CreateThreadFormData {
  content: string;
  reply_permission: 'Everyone' | 'Following' | 'Verified';
  medias?: FileList | File[]; 
  scheduled_post_time?: string; 
  community_id?: string;
  category_ids?: string; 
  poll?: string;
  parent_thread_id?: string;
}