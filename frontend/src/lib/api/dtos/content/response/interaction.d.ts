export interface InteractionResponse {
  message?: string;
}

export interface LikeThreadResponse extends InteractionResponse {}

export interface UnlikeThreadResponse extends InteractionResponse {}

export interface RepostThreadResponse extends InteractionResponse {}

export interface UnrepostThreadResponse extends InteractionResponse {}

export interface BookmarkThreadResponse extends InteractionResponse {}

export interface UnbookmarkThreadResponse extends InteractionResponse {}

export interface DeleteThreadResponse {
  thread_id: string;
}

export interface PinThreadResponse {
  thread_id: string;
}