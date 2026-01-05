import { Injectable } from '@nestjs/common';
import * as bcrypt from 'bcrypt';

@Injectable()
export class BenchmarkService {
  // Generate array of JSON objects
  generateJsonData(count: number) {
    const data = [];
    for (let i = 0; i < count; i++) {
      data.push({
        id: i,
        uuid: `uuid-${i}-${Date.now()}`,
        name: `User ${i}`,
        email: `user${i}@example.com`,
        isActive: i % 2 === 0,
        score: Math.random() * 100,
        tags: ['tag1', 'tag2', 'tag3'],
        metadata: {
          createdAt: new Date().toISOString(),
          updatedAt: new Date().toISOString(),
          version: 1,
        },
      });
    }
    return { count: data.length, data };
  }

  // Process incoming JSON
  processJson(data: any) {
    const processed = JSON.stringify(data);
    return {
      received: true,
      size: processed.length,
      keys: data ? Object.keys(data).length : 0,
    };
  }

  // Hash text with bcrypt (10 rounds)
  async hashText(text: string) {
    const saltRounds = 10;
    const hash = await bcrypt.hash(text, saltRounds);
    return { original: text, hash, rounds: saltRounds };
  }

  // Simulate I/O delay
  async simulateIo(ms: number): Promise<{ delayed: number; timestamp: number }> {
    const clampedMs = Math.min(ms, 5000); // Max 5 seconds
    await new Promise((resolve) => setTimeout(resolve, clampedMs));
    return { delayed: clampedMs, timestamp: Date.now() };
  }

  // Recursive fibonacci (intentionally inefficient for CPU test)
  fibonacci(n: number): { n: number; result: number } {
    const clampedN = Math.min(n, 40); // Limit to prevent hanging
    const fib = (num: number): number => {
      if (num <= 1) return num;
      return fib(num - 1) + fib(num - 2);
    };
    return { n: clampedN, result: fib(clampedN) };
  }

  // Allocate ~1MB of data
  allocateMemory() {
    const size = 1024 * 1024; // 1MB
    const buffer = Buffer.alloc(size, 'x');
    return {
      allocated: size,
      preview: buffer.toString('utf8', 0, 100),
      unit: 'bytes',
    };
  }
}
