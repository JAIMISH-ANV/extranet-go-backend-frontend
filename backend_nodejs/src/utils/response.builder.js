import { HTTP_STATUS, MESSAGES } from '../constants/index.js';

/**
 * Response Builder for consistent API responses
 */
export class ResponseBuilder {
  /**
   * Success response
   */
  static success(res, data, message = MESSAGES.SUCCESS, statusCode = HTTP_STATUS.OK, meta = {}) {
    return res.status(statusCode).json({
      status: 'success',
      message,
      data,
      ...(Object.keys(meta).length > 0 && { meta }),
      ...(res.locals.requestId && { request_id: res.locals.requestId }),
      timestamp: new Date().toISOString()
    });
  }

  /**
   * Success response with pagination
   */
  static successWithPagination(res, data, pagination, message = MESSAGES.SUCCESS, meta = {}) {
    return res.status(HTTP_STATUS.OK).json({
      status: 'success',
      message,
      data,
      pagination,
      ...(Object.keys(meta).length > 0 && { meta }),
      ...(res.locals.requestId && { request_id: res.locals.requestId }),
      timestamp: new Date().toISOString()
    });
  }

  /**
   * Created response
   */
  static created(res, data, message = MESSAGES.CREATED, meta = {}) {
    return this.success(res, data, message, HTTP_STATUS.CREATED, meta);
  }

  /**
   * No content response
   */
  static noContent(res) {
    return res.status(HTTP_STATUS.NO_CONTENT).send();
  }

  /**
   * Error response
   */
  static error(res, error, statusCode = HTTP_STATUS.INTERNAL_SERVER_ERROR) {
    const response = {
      status: 'error',
      message: error.message || MESSAGES.INTERNAL_ERROR,
      error_code: error.errorCode || 'INTERNAL_ERROR',
      ...(res.locals.requestId && { request_id: res.locals.requestId }),
      timestamp: new Date().toISOString()
    };

    // Add stack trace in development
    if (process.env.NODE_ENV === 'development' && error.stack) {
      response.stack = error.stack;
    }

    // Add details if available
    if (error.details) {
      response.details = error.details;
    }

    return res.status(statusCode).json(response);
  }

  /**
   * Validation error response
   */
  static validationError(res, errors) {
    return res.status(HTTP_STATUS.BAD_REQUEST).json({
      status: 'error',
      message: MESSAGES.INVALID_REQUEST,
      error_code: 'VALIDATION_ERROR',
      errors,
      ...(res.locals.requestId && { request_id: res.locals.requestId }),
      timestamp: new Date().toISOString()
    });
  }

  /**
   * Unauthorized response
   */
  static unauthorized(res, message = MESSAGES.AUTHENTICATION_REQUIRED) {
    return res.status(HTTP_STATUS.UNAUTHORIZED).json({
      status: 'error',
      message,
      error_code: 'AUTHENTICATION_ERROR',
      ...(res.locals.requestId && { request_id: res.locals.requestId }),
      timestamp: new Date().toISOString()
    });
  }

  /**
   * Forbidden response
   */
  static forbidden(res, message = MESSAGES.UNAUTHORIZED_ACCESS) {
    return res.status(HTTP_STATUS.FORBIDDEN).json({
      status: 'error',
      message,
      error_code: 'AUTHORIZATION_ERROR',
      ...(res.locals.requestId && { request_id: res.locals.requestId }),
      timestamp: new Date().toISOString()
    });
  }

  /**
   * Not found response
   */
  static notFound(res, message = MESSAGES.RESOURCE_NOT_FOUND) {
    return res.status(HTTP_STATUS.NOT_FOUND).json({
      status: 'error',
      message,
      error_code: 'NOT_FOUND',
      ...(res.locals.requestId && { request_id: res.locals.requestId }),
      timestamp: new Date().toISOString()
    });
  }

  /**
   * File download response
   */
  static fileDownload(res, fileName, stream) {
    res.setHeader('Content-Type', 'application/octet-stream');
    res.setHeader('Content-Disposition', `attachment; filename="${fileName}"`);
    res.setHeader('Content-Transfer-Encoding', 'binary');
    res.setHeader('Cache-Control', 'no-cache, no-store, must-revalidate');
    res.setHeader('Pragma', 'no-cache');
    res.setHeader('Expires', '0');
    
    return stream;
  }

  /**
   * Health check response
   */
  static health(res, status, statusCode = HTTP_STATUS.OK) {
    return res.status(statusCode).json(status);
  }
}

export default ResponseBuilder;
