import sql from 'mssql';

let pool = null;

/**
 * Initialize SQL Server connection pool
 */
export async function initDatabase(config, logger) {
  try {
    const dbConfig = {
      server: config.database.host,
      port: config.database.port,
      database: config.database.database,
      user: config.database.username,
      password: config.database.password,
      options: {
        encrypt: false, // For local dev
        trustServerCertificate: true,
        enableArithAbort: true
      },
      pool: {
        max: config.database.max_open_conns || 25,
        min: config.database.max_idle_conns || 5,
        idleTimeoutMillis: config.database.conn_max_idle_time_ms || 600000
      },
      requestTimeout: 30000,
      connectionTimeout: 15000
    };
    
    pool = await sql.connect(dbConfig);
    logger.info('✅ SQL Server connection pool initialized', {
      server: config.database.host,
      database: config.database.database
    });
    
    return pool;
  } catch (error) {
    logger.error('Failed to initialize SQL Server connection', { error: error.message });
    throw error;
  }
}

/**
 * Get the database pool instance
 */
export function getPool() {
  if (!pool) {
    throw new Error('Database pool not initialized. Call initDatabase first.');
  }
  return pool;
}

/**
 * Close the database connection
 */
export async function closeDatabase() {
  if (pool) {
    await pool.close();
    pool = null;
  }
}

/**
 * Check database health
 */
export async function checkDatabaseHealth() {
  try {
    const result = await pool.request().query('SELECT 1 as health');
    return result.recordset.length > 0;
  } catch (error) {
    return false;
  }
}

export default {
  initDatabase,
  getPool,
  closeDatabase,
  checkDatabaseHealth
};
