export const DEFAULT_LIST_PAGE_SIZE = 10

export const LIST_PAGE_SIZE_OPTIONS = [10, 25, 50, 100] as const

export type ListPageSize = (typeof LIST_PAGE_SIZE_OPTIONS)[number]

export function appendPageParams(
  params: Record<string, string | number>,
  page: number,
  pageSize: number,
): void {
  if (page > 1) params.page = page
  if (pageSize !== DEFAULT_LIST_PAGE_SIZE) params.page_size = pageSize
}
