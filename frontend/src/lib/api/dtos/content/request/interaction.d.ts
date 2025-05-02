export interface LikeThreadRequest {
  thread_id: string;
}

export interface UnlikeThreadRequest {
  thread_id: string;
}

export interface RepostThreadRequest {
  thread_id: string;
}

export interface UnrepostThreadRequest {
  thread_id: string;
}

export interface BookmarkThreadRequest {
  thread_id: string;
}

export interface UnbookmarkThreadRequest {
  thread_id: string;
}
