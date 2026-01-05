import { Injectable, OnModuleInit, OnModuleDestroy } from '@nestjs/common';
import { Pool, PoolClient } from 'pg';

@Injectable()
export class DatabaseService implements OnModuleInit, OnModuleDestroy {
  private pool: Pool;

  async onModuleInit() {
    this.pool = new Pool({
      host: 'localhost',
      port: 5432,
      user: 'benchmark',
      password: 'benchmark123',
      database: 'benchmark',
      max: 20, // Max pool size
      idleTimeoutMillis: 30000,
      connectionTimeoutMillis: 2000,
    });

    // Test connection
    try {
      const client = await this.pool.connect();
      console.log('PostgreSQL connected successfully');
      client.release();
    } catch (error) {
      console.error('PostgreSQL connection error:', error);
    }
  }

  async onModuleDestroy() {
    await this.pool.end();
  }

  // Simple read - get one user by ID
  async getUserById(id: number) {
    const result = await this.pool.query(
      'SELECT id, uuid, name, email, score, is_active, created_at FROM users WHERE id = $1',
      [id]
    );
    return result.rows[0] || null;
  }

  // Read multiple - get users with pagination
  async getUsers(limit: number = 10, offset: number = 0) {
    const result = await this.pool.query(
      'SELECT id, uuid, name, email, score, is_active FROM users ORDER BY id LIMIT $1 OFFSET $2',
      [limit, offset]
    );
    return result.rows;
  }

  // Complex read - search with filters
  async searchUsers(isActive: boolean) {
    const result = await this.pool.query(
      'SELECT id, uuid, name, email, score FROM users WHERE is_active = $1 LIMIT 100',
      [isActive]
    );
    return result.rows;
  }

  // Write operation - insert event
  async insertEvent(eventType: string, payload: object) {
    const result = await this.pool.query(
      'INSERT INTO events (event_type, payload) VALUES ($1, $2) RETURNING id, created_at',
      [eventType, JSON.stringify(payload)]
    );
    return result.rows[0];
  }

  // Aggregation query
  async getStats() {
    const result = await this.pool.query(`
      SELECT 
        COUNT(*) as total_users,
        COUNT(*) FILTER (WHERE is_active = true) as active_users,
        AVG(score) as avg_score,
        MAX(score) as max_score
      FROM users
    `);
    return result.rows[0];
  }

  // Transaction test
  async performTransaction() {
    const client = await this.pool.connect();
    try {
      await client.query('BEGIN');

      // Insert event
      const insertResult = await client.query(
        'INSERT INTO events (event_type, payload) VALUES ($1, $2) RETURNING id',
        ['transaction_test', JSON.stringify({ timestamp: Date.now() })]
      );

      // Read to verify
      const selectResult = await client.query(
        'SELECT COUNT(*) as count FROM events WHERE event_type = $1',
        ['transaction_test']
      );

      await client.query('COMMIT');

      return {
        insertedId: insertResult.rows[0].id,
        totalEvents: selectResult.rows[0].count,
      };
    } catch (error) {
      await client.query('ROLLBACK');
      throw error;
    } finally {
      client.release();
    }
  }
}
