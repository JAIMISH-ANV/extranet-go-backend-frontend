/**
 * Custom error types for structured error handling
 */

export class AppError extends Error {
  constructor(message, statusCode = 500, errorCode = 'INTERNAL_ERROR', details = null) {
    super(message);
    this.name = this.constructor.name;
    this.statusCode = statusCode;
    this.errorCode = errorCode;
    this.details = details;
    Error.captureStackTrace(this, this.constructor);
  }
}

export class ValidationError extends AppError {
  constructor(message, details = null) {
    super(message, 400, 'VALIDATION_ERROR', details);
  }
}

export class ExternalAPIError extends AppError {
  constructor(message, details = null) {
    super(message, 502, 'EXTERNAL_API_ERROR', details);
  }
}

export class DatabaseError extends AppError {
  constructor(message, details = null) {
    super(message, 500, 'DATABASE_ERROR', details);
  }
}

export class AuthenticationError extends AppError {
  constructor(message, details = null) {
    super(message, 401, 'AUTHENTICATION_ERROR', details);
  }
}

export class NotFoundError extends AppError {
  constructor(message, details = null) {
    super(message, 404, 'NOT_FOUND', details);
  }
}

/**
 * Check if error is an AppError instance
 */
export function isAppError(error) {
  return error instanceof AppError;
}

export default {
  AppError,
  ValidationError,
  ExternalAPIError,
  DatabaseError,
  AuthenticationError,
  NotFoundError,
  isAppError
};
