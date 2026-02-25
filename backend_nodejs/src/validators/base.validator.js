import { ValidationError } from '../utils/errors.js';

/**
 * Base Validator Class
 */
class BaseValidator {
  /**
   * Validate that field exists and is not empty
   */
  static required(value, fieldName) {
    if (value === undefined || value === null || value === '') {
      throw new ValidationError(`${fieldName} is required`);
    }
    return value;
  }

  /**
   * Validate string field
   */
  static string(value, fieldName, options = {}) {
    if (value !== undefined && value !== null) {
      if (typeof value !== 'string') {
        throw new ValidationError(`${fieldName} must be a string`);
      }

      if (options.minLength && value.length < options.minLength) {
        throw new ValidationError(`${fieldName} must be at least ${options.minLength} characters`);
      }

      if (options.maxLength && value.length > options.maxLength) {
        throw new ValidationError(`${fieldName} must be at most ${options.maxLength} characters`);
      }

      if (options.pattern && !options.pattern.test(value)) {
        throw new ValidationError(`${fieldName} format is invalid`);
      }
    }
    return value;
  }

  /**
   * Validate number field
   */
  static number(value, fieldName, options = {}) {
    if (value !== undefined && value !== null) {
      const num = Number(value);
      
      if (isNaN(num)) {
        throw new ValidationError(`${fieldName} must be a number`);
      }

      if (options.min !== undefined && num < options.min) {
        throw new ValidationError(`${fieldName} must be at least ${options.min}`);
      }

      if (options.max !== undefined && num > options.max) {
        throw new ValidationError(`${fieldName} must be at most ${options.max}`);
      }

      return num;
    }
    return value;
  }

  /**
   * Validate integer field
   */
  static integer(value, fieldName, options = {}) {
    const num = this.number(value, fieldName, options);
    if (num !== undefined && num !== null && !Number.isInteger(num)) {
      throw new ValidationError(`${fieldName} must be an integer`);
    }
    return num;
  }

  /**
   * Validate boolean field
   */
  static boolean(value, fieldName) {
    if (value !== undefined && value !== null) {
      if (typeof value === 'boolean') {
        return value;
      }
      if (value === 'true' || value === '1' || value === 1) {
        return true;
      }
      if (value === 'false' || value === '0' || value === 0) {
        return false;
      }
      throw new ValidationError(`${fieldName} must be a boolean`);
    }
    return value;
  }

  /**
   * Validate enum field
   */
  static enum(value, fieldName, allowedValues) {
    if (value !== undefined && value !== null) {
      if (!allowedValues.includes(value)) {
        throw new ValidationError(`${fieldName} must be one of: ${allowedValues.join(', ')}`);
      }
    }
    return value;
  }

  /**
   * Validate array field
   */
  static array(value, fieldName, options = {}) {
    if (value !== undefined && value !== null) {
      if (!Array.isArray(value)) {
        throw new ValidationError(`${fieldName} must be an array`);
      }

      if (options.minLength && value.length < options.minLength) {
        throw new ValidationError(`${fieldName} must have at least ${options.minLength} items`);
      }

      if (options.maxLength && value.length > options.maxLength) {
        throw new ValidationError(`${fieldName} must have at most ${options.maxLength} items`);
      }
    }
    return value;
  }

  /**
   * Validate email field
   */
  static email(value, fieldName) {
    if (value !== undefined && value !== null) {
      const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
      if (!emailRegex.test(value)) {
        throw new ValidationError(`${fieldName} must be a valid email address`);
      }
    }
    return value;
  }

  /**
   * Validate URL field
   */
  static url(value, fieldName) {
    if (value !== undefined && value !== null) {
      try {
        new URL(value);
      } catch (error) {
        throw new ValidationError(`${fieldName} must be a valid URL`);
      }
    }
    return value;
  }
}

export default BaseValidator;
