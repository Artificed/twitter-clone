// get categories
export interface CategoryDTO {
  id: string;
  name: string;
}

export interface GetCategoriesResponse {
  categories: CategoryDTO[];
}

export {};