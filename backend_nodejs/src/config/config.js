import fs from 'fs';
import path from 'path';
import yaml from 'js-yaml';
import { fileURLToPath } from 'url';
import dotenv from 'dotenv';

const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);

// Load environment variables
dotenv.config();

/**
 * Parse duration string to milliseconds
 * Supports: "120s", "10m", "1h", "24h"
 */
function parseDuration(durationStr) {
  if (!durationStr) return 0;
  
  const match = durationStr.match(/^(\d+)([smh])$/);
  if (!match) return 0;
  
  const [, value, unit] = match;
  const num = parseInt(value, 10);
  
  switch (unit) {
    case 's': return num * 1000;
    case 'm': return num * 60 * 1000;
    case 'h': return num * 60 * 60 * 1000;
    default: return 0;
  }
}

/**
 * Load configuration from file (YAML or JSON) with environment variable overrides
 * Priority: 
 * 1. Environment variables
 * 2. config.json (if exists)
 * 3. config.yaml (if exists)
 * 4. .env file
 */
export function loadConfig() {
  const configDir = path.join(__dirname, '../../config');
  let config = null;
  let configSource = 'default';
  
  // Try JSON first (faster to parse)
  const jsonPath = path.join(configDir, 'config.json');
  if (fs.existsSync(jsonPath)) {
    try {
      const fileContents = fs.readFileSync(jsonPath, 'utf8');
      config = JSON.parse(fileContents);
      configSource = 'config.json';
    } catch (error) {
      console.error('Failed to load config.json:', error.message);
    }
  }
  
  // Try YAML if JSON not found
  if (!config) {
    const yamlPath = path.join(configDir, 'config.yaml');
    if (fs.existsSync(yamlPath)) {
      try {
        const fileContents = fs.readFileSync(yamlPath, 'utf8');
        config = yaml.load(fileContents);
        configSource = 'config.yaml';
      } catch (error) {
        console.error('Failed to load config.yaml:', error.message);
      }
    }
  }
  
  if (!config) {
    throw new Error('Configuration file not found. Please create config.json or config.yaml in the config directory.');
  }
  
  console.log(`✓ Configuration loaded from ${configSource}`);
  
  // Apply environment variable overrides
  applyEnvOverrides(config);
  
  // Parse duration strings to milliseconds
  parseDurations(config);
  
  return config;
}

/**
 * Apply environment variable overrides to config
 */
function applyEnvOverrides(config) {
  // Server overrides
  if (process.env.PORT) config.server.port = parseInt(process.env.PORT, 10);
  if (process.env.NODE_ENV) config.server.environment = process.env.NODE_ENV;
  
  // Database overrides
  if (process.env.DATABASE_HOST) config.database.host = process.env.DATABASE_HOST;
  if (process.env.DATABASE_PORT) config.database.port = parseInt(process.env.DATABASE_PORT, 10);
  if (process.env.DATABASE_NAME) config.database.database = process.env.DATABASE_NAME;
  if (process.env.DATABASE_USER) config.database.username = process.env.DATABASE_USER;
  if (process.env.DATABASE_PASSWORD) config.database.password = process.env.DATABASE_PASSWORD;
  
  // Redis overrides
  if (process.env.REDIS_HOST) config.redis.host = process.env.REDIS_HOST;
  if (process.env.REDIS_PORT) config.redis.port = parseInt(process.env.REDIS_PORT, 10);
  if (process.env.REDIS_PASSWORD) config.redis.password = process.env.REDIS_PASSWORD;
  
  // NSE Extranet overrides
  if (process.env.NSE_EXTRANET_BASE_URL) config.extranet.base_url = process.env.NSE_EXTRANET_BASE_URL;
  if (process.env.NSE_MEMBER_CODE) config.extranet.member_code = process.env.NSE_MEMBER_CODE;
  if (process.env.NSE_LOGIN_ID) config.extranet.login_id = process.env.NSE_LOGIN_ID;
  if (process.env.NSE_PASSWORD) config.extranet.password = process.env.NSE_PASSWORD;
  
  // SFTP overrides
  if (process.env.SFTP_HOST) config.sftp.host = process.env.SFTP_HOST;
  if (process.env.SFTP_PORT) config.sftp.port = parseInt(process.env.SFTP_PORT, 10);
  if (process.env.SFTP_USERNAME) config.sftp.username = process.env.SFTP_USERNAME;
  if (process.env.SFTP_PASSWORD) config.sftp.password = process.env.SFTP_PASSWORD;
  
  // Auth overrides
  if (process.env.AUTH_JWT_SECRET) config.auth.jwt_secret = process.env.AUTH_JWT_SECRET;
  if (process.env.AUTH_ERP_VERIFY_URL) config.auth.erp_verify_url = process.env.AUTH_ERP_VERIFY_URL;
}

/**
 * Parse duration strings throughout config
 */
function parseDurations(config) {
  // Server timeouts
  config.server.read_timeout_ms = parseDuration(config.server.read_timeout);
  config.server.write_timeout_ms = parseDuration(config.server.write_timeout);
  config.server.idle_timeout_ms = parseDuration(config.server.idle_timeout);
  
  // Database timeouts
  config.database.conn_max_lifetime_ms = parseDuration(config.database.conn_max_lifetime);
  config.database.conn_max_idle_time_ms = parseDuration(config.database.conn_max_idle_time);
  
  // Extranet timeouts
  config.extranet.timeout_ms = parseDuration(config.extranet.timeout);
  config.extranet.retry_delay_ms = parseDuration(config.extranet.retry_delay);
  config.extranet.token_expiry_ms = parseDuration(config.extranet.token_expiry);
  
  // SFTP timeouts
  config.sftp.idle_timeout_ms = parseDuration(config.sftp.idle_timeout);
  config.sftp.timeout_ms = parseDuration(config.sftp.timeout);
  
  // Auth timeouts
  config.auth.token_expiry_ms = parseDuration(config.auth.token_expiry);
  
  // Circuit breaker
  config.circuit.interval_ms = parseDuration(config.circuit.interval);
  config.circuit.timeout_ms = parseDuration(config.circuit.timeout);
}

export default loadConfig;
