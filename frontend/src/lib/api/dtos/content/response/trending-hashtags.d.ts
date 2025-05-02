export interface TrendingHashtagDTO {
    text: string;
    thread_count: number;
}

export interface GetTrendingHashtagsResponse {
    trending_hashtags: TrendingHashtagDTO[];
}

export {}