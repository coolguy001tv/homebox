import type { ItemOut } from "./data-contracts";

export enum AttachmentTypes {
  Photo = "photo",
  Manual = "manual",
  Warranty = "warranty",
  Attachment = "attachment",
  Receipt = "receipt",
}

/**
 * ItemOut returned by attachment upload/import endpoints. It may carry a
 * transient purchase-date suggestion (YYYY-MM-DD) derived from the new photo;
 * the suggestion is never persisted by the backend.
 */
export type ItemWithPhotoDateSuggestion = ItemOut & {
  suggestedPurchaseTime?: string;
};

export type Result<T> = {
  item: T;
};

export interface PaginationResult<T> {
  items: T[];
  page: number;
  pageSize: number;
  total: number;
}
