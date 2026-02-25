/**
 * Application Constants
 * Central place for all constant values used across the application
 */

// HTTP Status Codes
export const HTTP_STATUS = {
  OK: 200,
  CREATED: 201,
  NO_CONTENT: 204,
  BAD_REQUEST: 400,
  UNAUTHORIZED: 401,
  FORBIDDEN: 403,
  NOT_FOUND: 404,
  CONFLICT: 409,
  UNPROCESSABLE_ENTITY: 422,
  INTERNAL_SERVER_ERROR: 500,
  BAD_GATEWAY: 502,
  SERVICE_UNAVAILABLE: 503,
  GATEWAY_TIMEOUT: 504
};

// Error Codes
export const ERROR_CODES = {
  VALIDATION_ERROR: 'VALIDATION_ERROR',
  AUTHENTICATION_ERROR: 'AUTHENTICATION_ERROR',
  AUTHORIZATION_ERROR: 'AUTHORIZATION_ERROR',
  NOT_FOUND: 'NOT_FOUND',
  DATABASE_ERROR: 'DATABASE_ERROR',
  EXTERNAL_API_ERROR: 'EXTERNAL_API_ERROR',
  INTERNAL_ERROR: 'INTERNAL_ERROR',
  RATE_LIMIT_ERROR: 'RATE_LIMIT_ERROR',
  TIMEOUT_ERROR: 'TIMEOUT_ERROR'
};

// API Response Messages
export const MESSAGES = {
  SUCCESS: 'Success',
  CREATED: 'Resource created successfully',
  UPDATED: 'Resource updated successfully',
  DELETED: 'Resource deleted successfully',
  
  // Extranet
  FILES_FETCHED: 'Files fetched successfully',
  FILE_DOWNLOADED: 'File downloaded successfully',
  
  // SFTP
  DIRECTORY_LISTED: 'Directory listed successfully',
  SFTP_FILE_DOWNLOADED: 'SFTP file downloaded successfully',
  
  // BhavCopy
  BHAVCOPY_PROCESSED: 'BhavCopy processed successfully',
  BHAVCOPY_FETCHED: 'BhavCopy data fetched successfully',
  
  // Auth
  AUTHENTICATION_REQUIRED: 'Authentication required',
  INVALID_TOKEN: 'Invalid or expired token',
  UNAUTHORIZED_ACCESS: 'Unauthorized access',
  
  // Errors
  INVALID_REQUEST: 'Invalid request payload',
  RESOURCE_NOT_FOUND: 'Resource not found',
  INTERNAL_ERROR: 'Internal server error',
  SERVICE_UNAVAILABLE: 'Service temporarily unavailable'
};

// Pagination Defaults
export const PAGINATION = {
  DEFAULT_PAGE: 1,
  DEFAULT_PER_PAGE: 50,
  MAX_PER_PAGE: 1000,
  MIN_PER_PAGE: 1
};

// Cache Keys
export const CACHE_KEYS = {
  EXTRANET_TOKEN: 'extranet:token',
  USER_SESSION: (userId) => `user:session:${userId}`,
  FILE_LIST: (outer, segment, path) => `files:${outer}:${segment}:${path}`
};

// Cache TTL (in seconds)
export const CACHE_TTL = {
  TOKEN: 36000,        // 10 hours
  FILE_LIST: 300,      // 5 minutes
  USER_SESSION: 86400  // 24 hours
};

// File Types
export const FILE_TYPES = {
  FOLDER: 'folder',
  FILE: 'file'
};

// API Types (for authentication)
export const API_TYPES = {
  SCHEDULER: 'scheduler',
  ERP: 'erp',
  USER: 'user'
};

// Allowed API Types for bypass auth
export const ALLOWED_API_TYPES = [
  API_TYPES.SCHEDULER,
  API_TYPES.ERP
];

// File Extensions
export const FILE_EXTENSIONS = [
  '.csv', '.gz', '.zip', '.txt', '.dat', '.pdf',
  '.xls', '.xlsx', '.xml', '.json', '.html', '.htm',
  '.log', '.CSV', '.GZ', '.ZIP', '.TXT', '.DAT'
];

// Request Headers
export const HEADERS = {
  AUTHORIZATION: 'authorization',
  CONTENT_TYPE: 'content-type',
  REQUEST_ID: 'x-request-id',
  USER_AGENT: 'user-agent'
};

// Log Levels
export const LOG_LEVELS = {
  ERROR: 'error',
  WARN: 'warn',
  INFO: 'info',
  DEBUG: 'debug'
};

// Database Tables
export const DB_TABLES = {
  EXTRANET_TOKEN: 'tbl_zInfo_Credential_extranet_token',
  BHAVCOPY: 'tbl_bhavcopy_data' // Example
};

// Retry Configuration
export const RETRY_CONFIG = {
  MAX_ATTEMPTS: 3,
  INITIAL_DELAY: 1000,  // 1 second
  MAX_DELAY: 10000,     // 10 seconds
  BACKOFF_FACTOR: 2
};

// NSE API Status Codes
export const NSE_STATUS = {
  TOKEN_EXPIRED: 803,
  UNAUTHORIZED: 401,
  FORBIDDEN: 403,
  NOT_FOUND: 404
};

// Environment Types
export const ENVIRONMENTS = {
  DEVELOPMENT: 'development',
  PRODUCTION: 'production',
  TEST: 'test',
  STAGING: 'staging'
};

export default {
  HTTP_STATUS,
  ERROR_CODES,
  MESSAGES,
  PAGINATION,
  CACHE_KEYS,
  CACHE_TTL,
  FILE_TYPES,
  API_TYPES,
  ALLOWED_API_TYPES,
  FILE_EXTENSIONS,
  HEADERS,
  LOG_LEVELS,
  DB_TABLES,
  RETRY_CONFIG,
  NSE_STATUS,
  ENVIRONMENTS
};
