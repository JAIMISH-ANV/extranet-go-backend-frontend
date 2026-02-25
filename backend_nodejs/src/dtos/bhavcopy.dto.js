import BaseValidator from './base.validator.js';

/**
 * Process BhavCopy Request DTO
 */
export class ProcessBhavCopyRequestDTO {
  constructor(data) {
    this.flag = BaseValidator.required(data.flag, 'flag');
    BaseValidator.string(this.flag, 'flag', { maxLength: 50 });
  }

  static fromRequest(req) {
    return new ProcessBhavCopyRequestDTO(req.query);
  }
}

/**
 * Fetch BhavCopy Request DTO
 */
export class FetchBhavCopyRequestDTO {
  constructor(data) {
    this.flag = BaseValidator.required(data.flag, 'flag');
    BaseValidator.string(this.flag, 'flag', { maxLength: 50 });
  }

  static fromRequest(req) {
    return new FetchBhavCopyRequestDTO(req.query);
  }
}

export default {
  ProcessBhavCopyRequestDTO,
  FetchBhavCopyRequestDTO
};
