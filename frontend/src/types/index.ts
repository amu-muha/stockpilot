export type UserRole = 'ADMIN' | 'MANAGER' | 'STAFF';

export interface User {
  id: string;
  name: string;
  email: string;
  role: UserRole;
  isActive: boolean;
  createdAt: string;
  updatedAt: string;
}

export interface Category {
  id: string;
  name: string;
  description: string;
  productCount?: number;
  createdAt: string;
  updatedAt: string;
}

export interface Supplier {
  id: string;
  name: string;
  email: string;
  phone: string;
  address: string;
  contactPerson: string;
  isActive: boolean;
  createdAt: string;
  updatedAt: string;
}

export interface Product {
  id: string;
  name: string;
  sku: string;
  description: string;
  price: number;
  costPrice: number;
  quantity: number;
  reorderLevel: number;
  categoryId?: string;
  categoryName?: string;
  supplierId?: string;
  supplierName?: string;
  isActive: boolean;
  createdAt: string;
  updatedAt: string;
}

export interface Pagination {
  page: number;
  limit: number;
  total: number;
  totalPages: number;
}

export interface StockMovement {
  id: string;
  productId: string;
  productName?: string;
  productSku?: string;
  userId: string;
  userName: string;
  movementType: 'STOCK_IN' | 'STOCK_OUT' | 'SALE' | 'ADJUSTMENT' | 'RETURN';
  quantity: number;
  referenceId?: string;
  note: string;
  createdAt: string;
}

export interface SaleItem {
  id: string;
  saleId: string;
  productId: string;
  productName: string;
  productSku: string;
  quantity: number;
  unitPrice: number;
  subtotal: number;
}

export interface Sale {
  id: string;
  userId: string;
  cashierName: string;
  totalAmount: number;
  status: 'COMPLETED' | 'CANCELLED';
  items?: SaleItem[];
  createdAt: string;
  updatedAt: string;
}

export interface AnalyticsOverview {
  totalProducts: number;
  totalCategories: number;
  totalSuppliers: number;
  totalInventoryValue: number;
  lowStockProducts: number;
  todaySales: number;
  monthlySales: number;
}

export interface DailySalesPoint {
  date: string;
  saleCount: number;
  totalSales: number;
}

export interface CategoryInventoryPoint {
  categoryName: string;
  productCount: number;
  totalUnits: number;
  totalValue: number;
}

export interface TopProduct {
  productId: string;
  name: string;
  sku: string;
  unitsSold: number;
  totalSales: number;
}

export interface StockAlert {
  productId: string;
  name: string;
  sku: string;
  quantity: number;
  reorderLevel: number;
  status: 'LOW_STOCK' | 'OUT_OF_STOCK';
}

export interface NotificationItem {
  id: string;
  userId: string;
  title: string;
  message: string;
  type: 'LOW_STOCK' | 'SALE_CREATED' | 'STOCK_UPDATED' | 'SYSTEM';
  isRead: boolean;
  createdAt: string;
}

export interface ApiEnvelope<T> {
  success: boolean;
  message?: string;
  data: T;
  error?: {
    code: string;
    details?: unknown;
  };
}

