<?php

declare(strict_types=1);

namespace Api;

use PDO;

final class UserRepository
{
    public function __construct(private readonly PDO $db) {}

    /** @return array<int, array<string, mixed>> */
    public function active(int $limit = 50): array
    {
        $stmt = $this->db->prepare(
            'SELECT id, email, name, created_at FROM users WHERE is_active ORDER BY id LIMIT :limit'
        );
        $stmt->bindValue(':limit', $limit, PDO::PARAM_INT);
        $stmt->execute();

        return $stmt->fetchAll(PDO::FETCH_ASSOC);
    }

    public function find(int $id): ?array
    {
        $stmt = $this->db->prepare('SELECT * FROM users WHERE id = ?');
        $stmt->execute([$id]);

        return $stmt->fetch(PDO::FETCH_ASSOC) ?: null;
    }

    public function create(string $email, string $name): int
    {
        if (!filter_var($email, FILTER_VALIDATE_EMAIL)) {
            throw new \InvalidArgumentException("Invalid email: {$email}");
        }

        $stmt = $this->db->prepare(
            'INSERT INTO users (email, name) VALUES (?, ?) RETURNING id'
        );
        $stmt->execute([$email, $name]);

        return (int) $stmt->fetchColumn();
    }
}
