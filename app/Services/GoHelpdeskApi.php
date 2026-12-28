<?php

namespace App\Services;

use Illuminate\Http\Client\ConnectionException;
use Illuminate\Http\Client\PendingRequest;
use Illuminate\Http\Client\Response;
use Illuminate\Http\UploadedFile;
use Illuminate\Support\Facades\Http;
use Illuminate\Support\Facades\Log;
use Illuminate\Validation\ValidationException;

class GoHelpdeskApi
{
    /**
     * @return array<int, array{id: int, name: string, description?: string|null}>
     */
    public function activeCategories(): array
    {
        $response = $this->send(fn () => $this->request()->get('/api/v1/categories'));
        $categories = $response->json('data');

        if (! is_array($categories)) {
            Log::error('Go backend returned an invalid category response.');
            abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
        }

        return $categories;
    }

    /**
     * @return array{csrf_token: string, set_cookie: string}
     */
    public function login(string $email, string $password, bool $remember): array
    {
        $response = $this->send(
            fn () => $this->request()->post('/api/v1/auth/login', [
                'email' => $email,
                'password' => $password,
                'remember' => $remember,
            ]),
            allowValidation: true,
        );
        if ($response->status() === 422) {
            $errors = $response->json('errors');
            if (is_array($errors)) {
                throw ValidationException::withMessages($this->validationMessages($errors));
            }
            Log::error('Go backend returned an invalid login validation response.');
            abort(503, 'Layanan autentikasi sementara tidak dapat digunakan. Silakan coba kembali.');
        }

        $result = $response->json();
        $setCookie = $response->header('Set-Cookie');
        if (! is_array($result)
            || ! is_array($result['user'] ?? null)
            || ! is_int($result['user']['id'] ?? null)
            || ! is_string($result['csrf_token'] ?? null)
            || ! $this->validGoToken($result['csrf_token'])
            || ! is_string($setCookie)
            || preg_match('/\Ahelpdesk_session=[A-Za-z0-9_-]{43};/', $setCookie) !== 1) {
            Log::error('Go backend returned an invalid login response.');
            abort(503, 'Layanan autentikasi sementara tidak dapat digunakan. Silakan coba kembali.');
        }

        return ['csrf_token' => $result['csrf_token'], 'set_cookie' => $setCookie];
    }

    /**
     * @return array{user: array<string, mixed>, csrf_token: string}|null
     */
    public function currentSession(string $sessionCookie): ?array
    {
        if (! $this->validGoToken($sessionCookie)) {
            return null;
        }
        $response = $this->send(
            fn () => $this->request()
                ->withHeaders(['Cookie' => 'helpdesk_session='.$sessionCookie])
                ->get('/api/v1/auth/session'),
            allowUnauthorized: true,
        );
        if ($response->status() === 401) {
            return null;
        }
        $result = $response->json();
        if (! is_array($result)
            || ! is_array($result['user'] ?? null)
            || ! is_int($result['user']['id'] ?? null)
            || ! is_string($result['user']['name'] ?? null)
            || ! is_string($result['user']['email'] ?? null)
            || ! is_array($result['user']['roles'] ?? null)
            || ! is_array($result['user']['permissions'] ?? null)
            || array_filter($result['user']['roles'], static fn (mixed $role): bool => ! is_string($role)) !== []
            || array_filter($result['user']['permissions'], static fn (mixed $permission): bool => ! is_string($permission)) !== []
            || ! is_string($result['csrf_token'] ?? null)) {
            Log::error('Go backend returned an invalid authentication session response.');
            abort(503, 'Layanan autentikasi sementara tidak dapat digunakan. Silakan coba kembali.');
        }

        return ['user' => $result['user'], 'csrf_token' => $result['csrf_token']];
    }

    public function logout(string $sessionCookie, string $csrfToken): void
    {
        if (! $this->validGoToken($sessionCookie) || ! $this->validGoToken($csrfToken)) {
            return;
        }
        $this->send(fn () => $this->request()
            ->withHeaders([
                'Cookie' => 'helpdesk_session='.$sessionCookie,
                'X-CSRF-Token' => $csrfToken,
            ])
            ->post('/api/v1/auth/logout'), allowUnauthorized: true);
    }

    public function requestPasswordReset(string $email): void
    {
        $response = $this->send(
            fn () => $this->request()
                ->withToken((string) config('services.go_backend.api_key'))
                ->post('/api/v1/auth/password-reset/request', ['email' => $email]),
            allowValidation: true,
        );
        if ($response->status() === 422) {
            $errors = $response->json('errors');
            if (is_array($errors)) {
                throw ValidationException::withMessages($this->validationMessages($errors));
            }
            Log::error('Go backend returned an invalid password reset request validation response.');
            abort(503, 'Layanan autentikasi sementara tidak dapat digunakan. Silakan coba kembali.');
        }

        if ($response->json('status') !== 'sent') {
            Log::error('Go backend returned an invalid password reset request response.');
            abort(503, 'Layanan autentikasi sementara tidak dapat digunakan. Silakan coba kembali.');
        }
    }

    /**
     * @param  array{email: string, token: string, password: string, password_confirmation: string}  $input
     */
    public function resetPassword(array $input): void
    {
        $response = $this->send(
            fn () => $this->request()
                ->withToken((string) config('services.go_backend.api_key'))
                ->post('/api/v1/auth/password-reset/reset', $input),
            allowValidation: true,
        );
        if ($response->status() === 422) {
            $errors = $response->json('errors');
            if (is_array($errors)) {
                throw ValidationException::withMessages($this->validationMessages($errors));
            }
            Log::error('Go backend returned an invalid password reset validation response.');
            abort(503, 'Layanan autentikasi sementara tidak dapat digunakan. Silakan coba kembali.');
        }

        if ($response->json('status') !== 'reset') {
            Log::error('Go backend returned an invalid password reset response.');
            abort(503, 'Layanan autentikasi sementara tidak dapat digunakan. Silakan coba kembali.');
        }
    }

    /**
     * @param  array<string, mixed>  $ticket
     * @return array<string, mixed>
     */
    public function createGuestTicket(array $ticket, ?string $ipAddress = null, ?string $userAgent = null): array
    {
        $ticket['category_id'] = filled($ticket['category_id'] ?? null) ? (int) $ticket['category_id'] : 0;
        $ticket['ip_address'] = $ipAddress ?? '';
        $ticket['user_agent'] = $userAgent ?? '';
        $response = $this->send(fn () => $this->request()->post('/api/v1/tickets', $ticket), allowValidation: true);

        if ($response->status() === 422) {
            $errors = $response->json('errors');
            if (is_array($errors)) {
                throw ValidationException::withMessages($this->validationMessages($errors));
            }

            Log::error('Go backend returned an invalid ticket validation response.');
            abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
        }

        $receipt = $response->json();
        $recipients = is_array($receipt) ? ($receipt['notifiable_user_ids'] ?? null) : null;
        $unreadCount = is_array($receipt) ? ($receipt['unread_count'] ?? null) : null;
        if (! is_array($receipt)
            || ! is_int($receipt['id'] ?? null)
            || $receipt['id'] < 1
            || ! is_string($receipt['ticket_number'] ?? null)
            || ! is_string($receipt['title'] ?? null)
            || ! is_string($receipt['reporter_name'] ?? null)
            || ! is_string($receipt['created_at'] ?? null)
            || ! is_array($recipients)
            || array_filter($recipients, static fn (mixed $id): bool => ! is_int($id) || $id < 1) !== []
            || ! is_int($unreadCount)
            || $unreadCount < 0) {
            Log::error('Go backend returned an invalid ticket receipt.');
            abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
        }

        return $receipt;
    }

    /**
     * @return array<string, mixed>|null
     */
    public function publicTicket(string $ticketNumber): ?array
    {
        $response = $this->send(
            fn () => $this->request()->get('/api/v1/tickets/'.rawurlencode($ticketNumber)),
            allowNotFound: true,
        );

        if (in_array($response->status(), [400, 404], true)) {
            return null;
        }

        $ticket = $response->json();
        if (! is_array($ticket)) {
            Log::error('Go backend returned an invalid public ticket response.');
            abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
        }

        return $ticket;
    }

    /**
     * @return array{ticket_number: string, title: string, reporter_name: string, created_at: string}|null
     */
    public function ticketSuccessReceipt(string $ticketNumber): ?array
    {
        $response = $this->send(
            fn () => $this->request()->get(
                '/api/v1/tickets/'.rawurlencode($ticketNumber).'/receipt',
            ),
            allowNotFound: true,
        );
        if (in_array($response->status(), [400, 404], true)) {
            return null;
        }

        $receipt = $response->json();
        if (! is_array($receipt)
            || ! is_string($receipt['ticket_number'] ?? null)
            || ! is_string($receipt['title'] ?? null)
            || ! is_string($receipt['reporter_name'] ?? null)
            || ! is_string($receipt['created_at'] ?? null)) {
            Log::error('Go backend returned an invalid ticket success receipt.');
            abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
        }

        return $receipt;
    }

    /**
     * @return array{data: array<int, array<string, mixed>>, links: array<int, array{url: string|null, label: string, active: bool}>, total: int, from: int|null, to: int|null}
     */
    public function searchPublicTickets(string $reporterName, int $page): array
    {
        $response = $this->send(fn () => $this->request()->get('/api/v1/tickets', [
            'reporter_name' => $reporterName,
            'page' => $page,
        ]));
        $results = $response->json();

        if (! is_array($results)
            || ! is_array($results['data'] ?? null)
            || ! is_array($results['links'] ?? null)) {
            Log::error('Go backend returned an invalid ticket search response.');
            abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
        }

        return $results;
    }

    /**
     * @param  array<string, string>  $filters
     * @return array{data: array<int, array<string, mixed>>, links: array<int, array{url: string|null, label: string, active: bool}>, total: int, from: int|null, to: int|null}
     */
    public function adminTickets(array $filters, int $page): array
    {
        $query = $filters + ['page' => (string) $page];
        $query = array_filter($query, static fn (string $value): bool => $value !== '');
        $response = $this->send(fn () => $this->request()
            ->withToken((string) config('services.go_backend.api_key'))
            ->get('/api/v1/admin/tickets', $query));
        $results = $response->json();

        if (! is_array($results)
            || ! is_array($results['data'] ?? null)
            || ! is_array($results['links'] ?? null)) {
            Log::error('Go backend returned an invalid admin ticket response.');
            abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
        }

        return $results;
    }

    /**
     * @return array{
     *   categories: array<int, array<string, mixed>>,
     *   departments: array<int, array<string, mixed>>,
     *   priorities: array<int, array<string, mixed>>,
     *   statuses: array<int, array<string, mixed>>,
     *   picUsers: array<int, array<string, mixed>>
     * }
     */
    public function adminTicketCreateOptions(): array
    {
        $response = $this->send(fn () => $this->request()
            ->withToken((string) config('services.go_backend.api_key'))
            ->get('/api/v1/admin/tickets/options'));
        $options = $response->json();
        $keys = ['categories', 'departments', 'priorities', 'statuses', 'picUsers'];

        if (! is_array($options)) {
            Log::error('Go backend returned invalid admin ticket creation options.');
            abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
        }
        foreach ($keys as $key) {
            if (! is_array($options[$key] ?? null)) {
                Log::error('Go backend returned invalid admin ticket creation options.', ['field' => $key]);
                abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
            }
        }

        return $options;
    }

    /**
     * @return array<string, mixed>
     */
    public function adminTicketDetail(int $ticketId, int $actorId): array
    {
        $response = $this->send(
            fn () => $this->request()
                ->withToken((string) config('services.go_backend.api_key'))
                ->get('/api/v1/admin/tickets/'.$ticketId, ['actor_id' => $actorId]),
            allowNotFound: true,
        );
        if ($response->status() === 404) {
            abort(404);
        }

        $detail = $response->json();
        if (! is_array($detail)
            || ! is_array($detail['ticket'] ?? null)
            || ! is_array($detail['statuses'] ?? null)
            || ! is_array($detail['priorities'] ?? null)
            || ! is_array($detail['departments'] ?? null)
            || ! is_array($detail['picUsers'] ?? null)
            || ! is_array($detail['allowed_status_ids'] ?? null)
            || array_filter($detail['allowed_status_ids'], static fn (mixed $id): bool => ! is_int($id) || $id < 1) !== []
            || ! is_array($detail['lock'] ?? null)
            || ! is_array($detail['ticket']['histories'] ?? null)
            || ! array_key_exists('priority_id', $detail['ticket'])
            || ! is_int($detail['ticket']['status_id'] ?? null)
            || (! is_int($detail['ticket']['priority_id'] ?? null) && ($detail['ticket']['priority_id'] ?? null) !== null)
            || ! is_bool($detail['ticket']['can_be_resolved'] ?? null)) {
            Log::error('Go backend returned an invalid admin ticket detail response.', ['ticket_id' => $ticketId]);
            abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
        }

        return $detail;
    }

    /**
     * @param  array<string, mixed>  $ticket
     * @return array{created: bool, id?: int, ticket_number?: string, message?: string, notifiable_user_ids?: array<int, int>, unread_count?: int}
     */
    public function createAdminTicket(
        array $ticket,
        int $actorId,
        string $actorName,
        string $actorType,
        ?string $ipAddress = null,
        ?string $userAgent = null,
    ): array {
        $nullableId = static fn (mixed $value): ?int => filled($value) ? (int) $value : null;
        $payload = [
            'reporter_name' => $ticket['reporter_name'] ?? '',
            'reporter_department' => $ticket['reporter_department'] ?? '',
            'reporter_floor' => $ticket['reporter_floor'] ?? '',
            'location' => $ticket['location'] ?? '',
            'title' => $ticket['title'] ?? '',
            'description' => $ticket['description'] ?? '',
            'category_id' => filled($ticket['category_id'] ?? null) ? (int) $ticket['category_id'] : 0,
            'department_id' => $nullableId($ticket['department_id'] ?? null),
            'priority_id' => $nullableId($ticket['priority_id'] ?? null),
            'pic_id' => $nullableId($ticket['pic_id'] ?? null),
            'status_id' => $nullableId($ticket['status_id'] ?? null),
            'actor_id' => $actorId,
            'actor_name' => $actorName,
            'actor_type' => $actorType,
            'ip_address' => $ipAddress ?? '',
            'user_agent' => $userAgent ?? '',
        ];
        $response = $this->send(
            fn () => $this->request()
                ->withToken((string) config('services.go_backend.api_key'))
                ->post('/api/v1/admin/tickets', $payload),
            allowForbidden: true,
            allowConflict: true,
            allowValidation: true,
        );

        if (in_array($response->status(), [403, 409], true)) {
            $message = $response->json('message');
            if (! is_string($message) || $message === '') {
                Log::error('Go backend returned an invalid admin ticket creation conflict response.');
                abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
            }

            return ['created' => false, 'message' => $message];
        }
        if ($response->status() === 422) {
            $errors = $response->json('errors');
            if (is_array($errors)) {
                throw ValidationException::withMessages($this->validationMessages($errors));
            }

            Log::error('Go backend returned an invalid admin ticket creation validation response.');
            abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
        }

        $result = $response->json();
        $recipients = is_array($result) ? ($result['notifiable_user_ids'] ?? null) : null;
        $unreadCount = is_array($result) ? ($result['unread_count'] ?? null) : null;
        if (! is_array($result)
            || ! is_int($result['id'] ?? null)
            || $result['id'] < 1
            || ! is_string($result['ticket_number'] ?? null)
            || ! is_array($recipients)
            || array_filter($recipients, static fn (mixed $id): bool => ! is_int($id) || $id < 1) !== []
            || ! is_int($unreadCount)
            || $unreadCount < 0) {
            Log::error('Go backend returned an invalid admin ticket creation response.');
            abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
        }

        return [
            'created' => true,
            'id' => $result['id'],
            'ticket_number' => $result['ticket_number'],
            'notifiable_user_ids' => $recipients,
            'unread_count' => $unreadCount,
        ];
    }

    /**
     * @return array{
     *   metrics: array<string, int>,
     *   categoryBreakdown: array<int, array{name: string, count: int}>,
     *   urgentTickets: array<int, array<string, mixed>>,
     *   itTeam: array<int, array<string, mixed>>,
     *   workflowStatuses: array<string, array{name: string, color_hex: string}>
     * }
     */
    public function adminDashboard(): array
    {
        $response = $this->send(fn () => $this->request()
            ->withToken((string) config('services.go_backend.api_key'))
            ->get('/api/v1/admin/dashboard'));
        $dashboard = $response->json();
        $metricKeys = ['total', 'open', 'in_progress', 'waiting', 'resolved', 'unresolved', 'urgent'];

        if (! is_array($dashboard)
            || ! is_array($dashboard['metrics'] ?? null)
            || ! is_array($dashboard['categoryBreakdown'] ?? null)
            || ! is_array($dashboard['urgentTickets'] ?? null)
            || ! is_array($dashboard['itTeam'] ?? null)
            || ! is_array($dashboard['workflowStatuses'] ?? null)
            || array_diff($metricKeys, array_keys($dashboard['metrics'])) !== []
            || array_filter($dashboard['metrics'], static fn (mixed $value): bool => ! is_int($value)) !== []) {
            Log::error('Go backend returned an invalid admin dashboard response.');
            abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
        }

        return $dashboard;
    }

    /**
     * @param  array<string, string>  $filters
     * @return array{
     *   logs: array{data: array<int, array<string, mixed>>, links: array<int, array<string, mixed>>, total: int, from: int|null, to: int|null},
     *   users: array<int, array{id: int, name: string}>,
     *   actions: array<int, string>
     * }
     */
    public function adminActivityLogs(array $filters, int $page): array
    {
        $query = $filters + ['page' => (string) $page];
        $query = array_filter($query, static fn (string $value): bool => $value !== '');
        $response = $this->send(fn () => $this->request()
            ->withToken((string) config('services.go_backend.api_key'))
            ->get('/api/v1/admin/activity-logs', $query));
        $result = $response->json();
        $logs = is_array($result) ? ($result['logs'] ?? null) : null;

        if (! is_array($logs)
            || ! is_array($logs['data'] ?? null)
            || ! is_array($logs['links'] ?? null)
            || ! is_int($logs['total'] ?? null)
            || ! (is_int($logs['from'] ?? null) || ($logs['from'] ?? null) === null)
            || ! (is_int($logs['to'] ?? null) || ($logs['to'] ?? null) === null)
            || ! is_array($result['users'] ?? null)
            || ! is_array($result['actions'] ?? null)
            || array_filter($result['actions'], static fn (mixed $action): bool => ! is_string($action)) !== []) {
            Log::error('Go backend returned an invalid admin activity log response.');
            abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
        }

        return [
            'logs' => $logs,
            'users' => $result['users'],
            'actions' => $result['actions'],
        ];
    }

    /**
     * @return array{data: array<int, array{id: int, name: string}>, links: array<int, array<string, mixed>>, total: int, from: int|null, to: int|null}
     */
    public function adminPermissions(int $page): array
    {
        $response = $this->send(fn () => $this->request()
            ->withToken((string) config('services.go_backend.api_key'))
            ->get('/api/v1/admin/permissions', ['page' => $page]));
        $result = $response->json();
        if (! is_array($result)
            || ! is_array($result['data'] ?? null)
            || array_filter($result['data'], static fn (mixed $permission): bool => ! is_array($permission)
                || ! is_int($permission['id'] ?? null)
                || ! is_string($permission['name'] ?? null)) !== []
            || ! is_array($result['links'] ?? null)
            || ! is_int($result['total'] ?? null)
            || ! (is_int($result['from'] ?? null) || ($result['from'] ?? null) === null)
            || ! (is_int($result['to'] ?? null) || ($result['to'] ?? null) === null)) {
            Log::error('Go backend returned an invalid admin permissions response.');
            abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
        }

        return [
            'data' => $result['data'],
            'links' => $result['links'],
            'total' => $result['total'],
            'from' => $result['from'],
            'to' => $result['to'],
        ];
    }

    /**
     * @return array<int, array{id: int, name: string}>
     */
    public function adminUserRoleOptions(): array
    {
        $response = $this->send(fn () => $this->request()
            ->withToken((string) config('services.go_backend.api_key'))
            ->get('/api/v1/admin/users/role-options'));
        $data = $response->json('data');
        if (! is_array($data)
            || array_filter($data, static fn (mixed $role): bool => ! is_array($role)
                || ! is_int($role['id'] ?? null)
                || ! is_string($role['name'] ?? null)) !== []) {
            Log::error('Go backend returned invalid admin user role options.');
            abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
        }

        return $data;
    }

    /**
     * @return array<int, array{id: int, name: string}>
     */
    public function adminRolePermissionOptions(): array
    {
        $response = $this->send(fn () => $this->request()
            ->withToken((string) config('services.go_backend.api_key'))
            ->get('/api/v1/admin/roles/permission-options'));
        $data = $response->json('data');
        if (! is_array($data)
            || array_filter($data, static fn (mixed $permission): bool => ! is_array($permission)
                || ! is_int($permission['id'] ?? null)
                || ! is_string($permission['name'] ?? null)) !== []) {
            Log::error('Go backend returned invalid admin role permission options.');
            abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
        }

        return $data;
    }

    /**
     * @param  array<string, string>  $filters
     * @return array<string, mixed>
     */
    public function adminUsers(array $filters, int $page): array
    {
        $query = $filters + ['page' => (string) $page];
        $query = array_filter($query, static fn (string $value): bool => $value !== '');
        $response = $this->send(fn () => $this->request()
            ->withToken((string) config('services.go_backend.api_key'))
            ->get('/api/v1/admin/users', $query));
        $result = $response->json();
        if (! $this->validAdminRBACPage($result, 'users')) {
            Log::error('Go backend returned an invalid admin users response.');
            abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
        }

        return $result;
    }

    /**
     * @return array<string, mixed>
     */
    public function adminUser(int $userId): array
    {
        $response = $this->send(
            fn () => $this->request()
                ->withToken((string) config('services.go_backend.api_key'))
                ->get('/api/v1/admin/users/'.$userId),
            allowNotFound: true,
        );
        if ($response->status() === 404) {
            abort(404);
        }
        $user = $response->json();
        if (! $this->validAdminRBACUser($user)) {
            Log::error('Go backend returned an invalid admin user response.');
            abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
        }

        return $user;
    }

    /**
     * @param  array<string, mixed>  $data
     * @return array<string, mixed>
     */
    public function createAdminUser(array $data): array
    {
        $response = $this->send(
            fn () => $this->request()
                ->withToken((string) config('services.go_backend.api_key'))
                ->post('/api/v1/admin/users', $data),
            allowValidation: true,
            allowConflict: true,
        );
        $this->throwAdminRBACValidation($response);
        $user = $response->json();
        if (! $this->validAdminRBACUser($user)) {
            Log::error('Go backend returned an invalid created admin user response.');
            abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
        }

        return $user;
    }

    /**
     * @param  array<string, mixed>  $data
     * @return array<string, mixed>
     */
    public function updateAdminUser(int $userId, array $data): array
    {
        $response = $this->send(
            fn () => $this->request()
                ->withToken((string) config('services.go_backend.api_key'))
                ->put('/api/v1/admin/users/'.$userId, $data),
            allowNotFound: true,
            allowValidation: true,
            allowConflict: true,
        );
        if ($response->status() === 404) {
            abort(404);
        }
        $this->throwAdminRBACValidation($response);
        $user = $response->json();
        if (! $this->validAdminRBACUser($user)) {
            Log::error('Go backend returned an invalid updated admin user response.');
            abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
        }

        return $user;
    }

    /**
     * @return array{deleted: bool, name: string}
     */
    public function deleteAdminUser(int $userId): array
    {
        $response = $this->send(
            fn () => $this->request()
                ->withToken((string) config('services.go_backend.api_key'))
                ->delete('/api/v1/admin/users/'.$userId),
            allowNotFound: true,
            allowConflict: true,
        );
        if ($response->status() === 404) {
            abort(404);
        }
        if ($response->status() === 409) {
            return ['deleted' => false, 'name' => ''];
        }
        $result = $response->json();
        if (! is_array($result) || ($result['deleted'] ?? null) !== true || ! is_string($result['name'] ?? null)) {
            Log::error('Go backend returned an invalid admin user deletion response.');
            abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
        }

        return ['deleted' => true, 'name' => $result['name']];
    }

    /**
     * @param  array<string, string>  $filters
     * @return array<string, mixed>
     */
    public function adminRoles(array $filters, int $page): array
    {
        $query = $filters + ['page' => (string) $page];
        $query = array_filter($query, static fn (string $value): bool => $value !== '');
        $response = $this->send(fn () => $this->request()
            ->withToken((string) config('services.go_backend.api_key'))
            ->get('/api/v1/admin/roles', $query));
        $result = $response->json();
        if (! $this->validAdminRBACPage($result, 'roles')) {
            Log::error('Go backend returned an invalid admin roles response.');
            abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
        }

        return $result;
    }

    /**
     * @return array<string, mixed>
     */
    public function adminRole(int $roleId): array
    {
        $response = $this->send(
            fn () => $this->request()
                ->withToken((string) config('services.go_backend.api_key'))
                ->get('/api/v1/admin/roles/'.$roleId),
            allowNotFound: true,
        );
        if ($response->status() === 404) {
            abort(404);
        }
        $role = $response->json();
        if (! $this->validAdminRBACRole($role)) {
            Log::error('Go backend returned an invalid admin role response.');
            abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
        }

        return $role;
    }

    /**
     * @param  array<string, mixed>  $data
     * @return array<string, mixed>
     */
    public function createAdminRole(array $data): array
    {
        $response = $this->send(
            fn () => $this->request()
                ->withToken((string) config('services.go_backend.api_key'))
                ->post('/api/v1/admin/roles', $data),
            allowValidation: true,
        );
        $this->throwAdminRBACValidation($response);
        $role = $response->json();
        if (! $this->validAdminRBACRole($role)) {
            Log::error('Go backend returned an invalid created admin role response.');
            abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
        }

        return $role;
    }

    /**
     * @param  array<string, mixed>  $data
     * @return array<string, mixed>
     */
    public function updateAdminRole(int $roleId, array $data): array
    {
        $response = $this->send(
            fn () => $this->request()
                ->withToken((string) config('services.go_backend.api_key'))
                ->put('/api/v1/admin/roles/'.$roleId, $data),
            allowNotFound: true,
            allowValidation: true,
            allowConflict: true,
        );
        if ($response->status() === 404) {
            abort(404);
        }
        $this->throwAdminRBACValidation($response);
        $role = $response->json();
        if (! $this->validAdminRBACRole($role)) {
            Log::error('Go backend returned an invalid updated admin role response.');
            abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
        }

        return $role;
    }

    /**
     * @return array{deleted: bool, name: string}
     */
    public function deleteAdminRole(int $roleId): array
    {
        $response = $this->send(
            fn () => $this->request()
                ->withToken((string) config('services.go_backend.api_key'))
                ->delete('/api/v1/admin/roles/'.$roleId),
            allowNotFound: true,
            allowConflict: true,
        );
        if ($response->status() === 404) {
            abort(404);
        }
        if ($response->status() === 409) {
            return ['deleted' => false, 'name' => ''];
        }
        $result = $response->json();
        if (! is_array($result) || ($result['deleted'] ?? null) !== true || ! is_string($result['name'] ?? null)) {
            Log::error('Go backend returned an invalid admin role deletion response.');
            abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
        }

        return ['deleted' => true, 'name' => $result['name']];
    }

    /**
     * @return array{notifications: array<string, mixed>, unread_count: int}
     */
    public function adminNotifications(int $userId, int $page): array
    {
        $response = $this->send(fn () => $this->request()
            ->withToken((string) config('services.go_backend.api_key'))
            ->get('/api/v1/admin/notifications', [
                'user_id' => $userId,
                'page' => $page,
            ]));
        $result = $response->json();
        $notifications = is_array($result) ? ($result['notifications'] ?? null) : null;
        if (! is_array($notifications)
            || ! is_array($notifications['data'] ?? null)
            || ! is_array($notifications['links'] ?? null)
            || ! is_int($notifications['current_page'] ?? null)
            || ! is_int($notifications['last_page'] ?? null)
            || ! is_int($notifications['total'] ?? null)
            || ! is_int($result['unread_count'] ?? null)
            || $result['unread_count'] < 0) {
            Log::error('Go backend returned an invalid admin notifications response.');
            abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
        }

        return [
            'notifications' => $notifications,
            'unread_count' => $result['unread_count'],
        ];
    }

    public function markAdminNotificationAsRead(int $userId, string $notificationId): void
    {
        $response = $this->send(
            fn () => $this->request()
                ->withToken((string) config('services.go_backend.api_key'))
                ->patch('/api/v1/admin/notifications/'.rawurlencode($notificationId).'/read', [
                    'user_id' => $userId,
                ]),
            allowNotFound: true,
        );
        if ($response->status() === 404) {
            abort(404);
        }
    }

    public function markAllAdminNotificationsAsRead(int $userId): void
    {
        $this->send(fn () => $this->request()
            ->withToken((string) config('services.go_backend.api_key'))
            ->patch('/api/v1/admin/notifications/read-all', ['user_id' => $userId]));
    }

    public function unreadAdminNotificationCount(int $userId): int
    {
        $response = $this->send(fn () => $this->request()
            ->withToken((string) config('services.go_backend.api_key'))
            ->get('/api/v1/admin/notifications/unread-count', ['user_id' => $userId]));
        $count = $response->json('unread_count');
        if (! is_int($count) || $count < 0) {
            Log::error('Go backend returned an invalid unread notification count.');
            abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
        }

        return $count;
    }

    /**
     * @return array{
     *   dateFrom: string,
     *   dateTo: string,
     *   totalTickets: int,
     *   byCategory: array<int, array<string, mixed>>,
     *   byStatus: array<int, array<string, mixed>>,
     *   byPriority: array<int, array<string, mixed>>,
     *   tickets: array<int, array<string, mixed>>
     * }
     */
    public function adminReport(string $dateFrom, string $dateTo): array
    {
        $response = $this->send(fn () => $this->request()
            ->withToken((string) config('services.go_backend.api_key'))
            ->get('/api/v1/admin/reports', [
                'date_from' => $dateFrom,
                'date_to' => $dateTo,
            ]));
        $report = $response->json();

        if (! is_array($report)
            || ! is_string($report['dateFrom'] ?? null)
            || ! is_string($report['dateTo'] ?? null)
            || ! is_int($report['totalTickets'] ?? null)
            || ! is_array($report['byCategory'] ?? null)
            || ! is_array($report['byStatus'] ?? null)
            || ! is_array($report['byPriority'] ?? null)
            || ! is_array($report['tickets'] ?? null)) {
            Log::error('Go backend returned an invalid admin report response.');
            abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
        }

        return $report;
    }

    public function exportAdminReport(string $dateFrom, string $dateTo, string $printedAt): string
    {
        $response = $this->send(fn () => $this->request()
            ->withToken((string) config('services.go_backend.api_key'))
            ->get('/api/v1/admin/reports/export', [
                'date_from' => $dateFrom,
                'date_to' => $dateTo,
                'printed_at' => $printedAt,
            ]));
        $csv = $response->body();

        if (! str_starts_with($csv, "\xEF\xBB\xBF")) {
            Log::error('Go backend returned an invalid admin report CSV response.');
            abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
        }

        return $csv;
    }

    /**
     * @return array{
     *   status: array<string, string>,
     *   priority: array<string, string>,
     *   status_by_id: array<int, string>,
     *   priority_by_id: array<int, string>
     * }
     */
    public function appearanceColors(): array
    {
        $response = $this->send(fn () => $this->request()->get('/api/v1/appearance/colors'));
        $colors = $response->json();

        if (! is_array($colors)
            || ! is_array($colors['status'] ?? null)
            || ! is_array($colors['priority'] ?? null)
            || ! is_array($colors['status_by_id'] ?? null)
            || ! is_array($colors['priority_by_id'] ?? null)) {
            Log::error('Go backend returned an invalid appearance colors response.');
            abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
        }

        return $colors;
    }

    /**
     * @return array<int, array<string, mixed>>
     */
    public function adminMasterData(string $resource): array
    {
        $resource = $this->masterDataResource($resource);
        $response = $this->send(fn () => $this->request()
            ->withToken((string) config('services.go_backend.api_key'))
            ->get('/api/v1/admin/master/'.$resource));
        $items = $response->json('data');

        if (! is_array($items)) {
            Log::error('Go backend returned an invalid admin master data response.', ['resource' => $resource]);
            abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
        }

        return $items;
    }

    /**
     * @param  array<string, mixed>  $data
     */
    public function createAdminMasterData(string $resource, array $data): void
    {
        $resource = $this->masterDataResource($resource);
        $data = $this->withMasterDataActor($data);
        $response = $this->send(
            fn () => $this->request()
                ->withToken((string) config('services.go_backend.api_key'))
                ->post('/api/v1/admin/master/'.$resource, $data),
            allowValidation: true,
        );
        if ($response->status() === 422) {
            $errors = $response->json('errors');
            if (is_array($errors)) {
                throw ValidationException::withMessages($this->validationMessages($errors));
            }

            Log::error('Go backend returned an invalid admin master data validation response.', ['resource' => $resource]);
            abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
        }
        $result = $response->json();

        if (! is_array($result) || ! is_int($result['id'] ?? null) || $result['id'] < 1) {
            Log::error('Go backend returned an invalid admin master data creation response.', ['resource' => $resource]);
            abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
        }
    }

    /**
     * @param  array<string, mixed>  $data
     */
    public function updateAdminMasterData(string $resource, int $id, array $data): void
    {
        $resource = $this->masterDataResource($resource);
        $data = $this->withMasterDataActor($data);
        $response = $this->send(
            fn () => $this->request()
                ->withToken((string) config('services.go_backend.api_key'))
                ->put('/api/v1/admin/master/'.$resource.'/'.$id, $data),
            allowNotFound: true,
            allowValidation: true,
        );

        if ($response->status() === 404) {
            abort(404);
        }
        if ($response->status() === 422) {
            $errors = $response->json('errors');
            if (is_array($errors)) {
                throw ValidationException::withMessages($this->validationMessages($errors));
            }

            Log::error('Go backend returned an invalid admin master data validation response.', ['resource' => $resource]);
            abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
        }
    }

    /**
     * @return array{deleted: bool, name: string, ticket_count: int}
     */
    public function deleteAdminMasterData(string $resource, int $id): array
    {
        $resource = $this->masterDataResource($resource);
        $actor = $this->withMasterDataActor([]);
        $response = $this->send(
            fn () => $this->request()
                ->withToken((string) config('services.go_backend.api_key'))
                ->delete('/api/v1/admin/master/'.$resource.'/'.$id, $actor),
            allowNotFound: true,
            allowConflict: true,
            allowValidation: true,
        );

        if ($response->status() === 404) {
            abort(404);
        }
        if ($response->status() === 422) {
            $errors = $response->json('errors');
            if (is_array($errors)) {
                throw ValidationException::withMessages($this->validationMessages($errors));
            }

            Log::error('Go backend returned an invalid admin master data validation response.', ['resource' => $resource]);
            abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
        }
        $result = $response->json();
        if (! is_array($result)) {
            Log::error('Go backend returned an invalid admin master data deletion response.', ['resource' => $resource]);
            abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
        }
        if ($response->status() === 409) {
            $count = $result['ticket_count'] ?? null;
            if (! is_string($result['name'] ?? null) || ! is_int($count) || $count < 1) {
                Log::error('Go backend returned an invalid master data conflict response.', ['resource' => $resource]);
                abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
            }

            return ['deleted' => false, 'name' => $result['name'], 'ticket_count' => $count];
        }
        if (! is_string($result['name'] ?? null)
            || ($result['deleted'] ?? null) !== true
            || $response->status() !== 200) {
            Log::error('Go backend returned an invalid admin master data deletion result.', ['resource' => $resource]);
            abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
        }

        return ['deleted' => true, 'name' => $result['name'], 'ticket_count' => 0];
    }

    /**
     * @param  array<string, mixed>  $update
     * @return array{updated: bool, ticket_number?: string, message?: string}
     */
    public function updateAdminTicket(
        int $ticketId,
        array $update,
        int $actorId,
        string $actorName,
        string $actorType,
        int $lockMinutes,
        ?string $ipAddress = null,
        ?string $userAgent = null,
    ): array {
        $payload = [
            'actor_id' => $actorId,
            'actor_name' => $actorName,
            'actor_type' => $actorType,
            'ip_address' => $ipAddress ?? '',
            'user_agent' => $userAgent ?? '',
            'status_id' => $update['status_id'] ?? null,
            'priority_id' => $update['priority_id'] ?? null,
            'department_id' => $update['department_id'] ?? null,
            'department_id_provided' => array_key_exists('department_id', $update),
            'pic_id' => $update['pic_id'] ?? null,
            'resolution_notes' => $update['resolution_notes'] ?? null,
            'note' => $update['note'] ?? '',
            'lock_minutes' => $lockMinutes,
        ];

        $response = $this->send(
            fn () => $this->request()
                ->withToken((string) config('services.go_backend.api_key'))
                ->put('/api/v1/admin/tickets/'.$ticketId, $payload),
            allowNotFound: true,
            allowConflict: true,
            allowValidation: true,
        );

        if ($response->status() === 404) {
            abort(404);
        }

        if ($response->status() === 409) {
            $message = $response->json('message');
            if (! is_string($message) || $message === '') {
                Log::error('Go backend returned an invalid ticket update conflict response.');
                abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
            }

            return ['updated' => false, 'message' => $message];
        }

        if ($response->status() === 422) {
            $errors = $response->json('errors');
            if (is_array($errors)) {
                throw ValidationException::withMessages($this->validationMessages($errors));
            }

            Log::error('Go backend returned an invalid ticket update validation response.');
            abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
        }

        $result = $response->json();
        if (! is_array($result) || ! is_string($result['ticket_number'] ?? null)) {
            Log::error('Go backend returned an invalid ticket update response.');
            abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
        }

        return ['updated' => true, 'ticket_number' => $result['ticket_number']];
    }

    /**
     * @return array{updated: bool, ticket_number?: string, message?: string}
     */
    public function takeOverAdminTicket(
        int $ticketId,
        int $actorId,
        string $actorName,
        ?string $ipAddress = null,
        ?string $userAgent = null,
    ): array {
        $response = $this->send(
            fn () => $this->request()
                ->withToken((string) config('services.go_backend.api_key'))
                ->post('/api/v1/admin/tickets/'.$ticketId.'/take-over', [
                    'actor_id' => $actorId,
                    'actor_name' => $actorName,
                    'actor_type' => 'Superadmin',
                    'ip_address' => $ipAddress ?? '',
                    'user_agent' => $userAgent ?? '',
                ]),
            allowNotFound: true,
            allowConflict: true,
            allowValidation: true,
        );

        if ($response->status() === 404) {
            abort(404);
        }

        if ($response->status() === 409) {
            $message = $response->json('message');
            if (! is_string($message) || $message === '') {
                Log::error('Go backend returned an invalid ticket takeover conflict response.');
                abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
            }

            return ['updated' => false, 'message' => $message];
        }

        if ($response->status() === 422) {
            $errors = $response->json('errors');
            if (is_array($errors)) {
                throw ValidationException::withMessages($this->validationMessages($errors));
            }

            Log::error('Go backend returned an invalid ticket takeover validation response.');
            abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
        }

        $result = $response->json();
        if (! is_array($result) || ! is_string($result['ticket_number'] ?? null)) {
            Log::error('Go backend returned an invalid ticket takeover response.');
            abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
        }

        return ['updated' => true, 'ticket_number' => $result['ticket_number']];
    }

    /**
     * @return array{updated: bool, ticket_number?: string, message?: string}
     */
    public function reopenAdminTicket(
        int $ticketId,
        mixed $note,
        int $actorId,
        string $actorName,
        ?string $ipAddress = null,
        ?string $userAgent = null,
    ): array {
        $response = $this->send(
            fn () => $this->request()
                ->withToken((string) config('services.go_backend.api_key'))
                ->post('/api/v1/admin/tickets/'.$ticketId.'/reopen', [
                    'actor_id' => $actorId,
                    'actor_name' => $actorName,
                    'actor_type' => 'Superadmin',
                    'note' => $note,
                    'ip_address' => $ipAddress ?? '',
                    'user_agent' => $userAgent ?? '',
                ]),
            allowNotFound: true,
            allowConflict: true,
            allowValidation: true,
        );

        if ($response->status() === 404) {
            abort(404);
        }

        if ($response->status() === 409) {
            $message = $response->json('message');
            if (! is_string($message) || $message === '') {
                Log::error('Go backend returned an invalid ticket reopen conflict response.');
                abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
            }

            return ['updated' => false, 'message' => $message];
        }

        if ($response->status() === 422) {
            $errors = $response->json('errors');
            if (is_array($errors)) {
                throw ValidationException::withMessages($this->validationMessages($errors));
            }

            Log::error('Go backend returned an invalid ticket reopen validation response.');
            abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
        }

        $result = $response->json();
        if (! is_array($result) || ! is_string($result['ticket_number'] ?? null)) {
            Log::error('Go backend returned an invalid ticket reopen response.');
            abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
        }

        return ['updated' => true, 'ticket_number' => $result['ticket_number']];
    }

    /**
     * @return array{updated: bool, ticket_number?: string, message?: string}
     */
    public function resolveAdminTicket(
        int $ticketId,
        array $resolution,
        ?UploadedFile $proof,
        int $actorId,
        string $actorName,
        string $actorType,
        int $lockMinutes,
        ?string $ipAddress = null,
        ?string $userAgent = null,
    ): array {
        $pendingRequest = $this->request($proof !== null)->withToken((string) config('services.go_backend.api_key'));
        if ($proof !== null) {
            $path = $proof->getRealPath();
            $content = is_string($path) ? file_get_contents($path) : false;
            if ($content === false) {
                Log::error('Unable to read uploaded ticket proof before sending it to Go.');
                abort(503, 'Bukti foto tidak dapat dibaca. Silakan coba kembali.');
            }
            $pendingRequest->attach(
                'proof_photo',
                $content,
                $proof->getClientOriginalName(),
                ['Content-Type' => $proof->getMimeType() ?: 'application/octet-stream'],
            );
        }

        $response = $this->send(
            fn () => $pendingRequest->post('/api/v1/admin/tickets/'.$ticketId.'/resolve', [
                'actor_id' => $actorId,
                'actor_name' => $actorName,
                'actor_type' => $actorType,
                'ip_address' => $ipAddress ?? '',
                'user_agent' => $userAgent ?? '',
                'resolution_notes' => $resolution['resolution_notes'] ?? null,
                'note' => $resolution['note'] ?? '',
                'lock_minutes' => $lockMinutes,
            ]),
            allowNotFound: true,
            allowConflict: true,
            allowValidation: true,
        );

        if ($response->status() === 404) {
            abort(404);
        }

        if ($response->status() === 409) {
            $message = $response->json('message');
            if (! is_string($message) || $message === '') {
                Log::error('Go backend returned an invalid ticket resolution conflict response.');
                abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
            }

            return ['updated' => false, 'message' => $message];
        }

        if ($response->status() === 422) {
            $errors = $response->json('errors');
            if (is_array($errors)) {
                throw ValidationException::withMessages($this->validationMessages($errors));
            }

            Log::error('Go backend returned an invalid ticket resolution validation response.');
            abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
        }

        $result = $response->json();
        if (! is_array($result) || ! is_string($result['ticket_number'] ?? null)) {
            Log::error('Go backend returned an invalid ticket resolution response.');
            abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
        }

        return ['updated' => true, 'ticket_number' => $result['ticket_number']];
    }

    public function adminTicketProof(int $ticketId, int $attachmentId): Response
    {
        return $this->send(
            fn () => $this->request()
                ->withToken((string) config('services.go_backend.api_key'))
                ->get('/api/v1/admin/tickets/'.$ticketId.'/attachments/'.$attachmentId),
            allowNotFound: true,
        );
    }

    /**
     * @return array{deleted: bool, ticket_number: string}
     */
    public function deleteAdminTicket(
        int $ticketId,
        int $actorId,
        string $actorName,
        ?string $ipAddress = null,
        ?string $userAgent = null,
    ): array {
        $response = $this->send(
            fn () => $this->request()
                ->withToken((string) config('services.go_backend.api_key'))
                ->delete('/api/v1/admin/tickets/'.$ticketId, [
                    'actor_id' => $actorId,
                    'actor_name' => $actorName,
                    'actor_type' => 'Superadmin',
                    'ip_address' => $ipAddress ?? '',
                    'user_agent' => $userAgent ?? '',
                ]),
            allowNotFound: true,
            allowValidation: true,
        );

        if ($response->status() === 404) {
            abort(404);
        }

        if ($response->status() === 422) {
            $errors = $response->json('errors');
            if (is_array($errors)) {
                throw ValidationException::withMessages($this->validationMessages($errors));
            }

            Log::error('Go backend returned an invalid ticket deletion validation response.');
            abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
        }

        $result = $response->json();
        if (! is_array($result) || ! is_string($result['ticket_number'] ?? null)) {
            Log::error('Go backend returned an invalid ticket deletion response.');
            abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
        }

        return [
            'deleted' => true,
            'ticket_number' => $result['ticket_number'],
        ];
    }

    private function request(bool $multipart = false): PendingRequest
    {
        $request = Http::baseUrl(rtrim((string) config('services.go_backend.url'), '/'))
            ->acceptJson()
            ->connectTimeout((int) config('services.go_backend.connect_timeout', 2))
            ->timeout((int) config('services.go_backend.timeout', 10));
        if (! $multipart) {
            $request->asJson();
        }

        $sessionCookie = request()->cookie('helpdesk_session');
        $csrfToken = request()->attributes->get('go_csrf_token');
        $clientIp = request()->ip();
        $clientUserAgent = request()->userAgent();
        $headers = [];
        if (is_string($clientIp) && $clientIp !== '') {
            $headers['X-Helpdesk-Client-IP'] = $clientIp;
        }
        if (is_string($clientUserAgent) && $clientUserAgent !== '') {
            $headers['X-Helpdesk-Client-User-Agent'] = $clientUserAgent;
        }
        if (is_string($sessionCookie) && $this->validGoToken($sessionCookie)) {
            if (is_string($csrfToken) && $this->validGoToken($csrfToken)) {
                $headers['X-CSRF-Token'] = $csrfToken;
            }
            $headers['Cookie'] = 'helpdesk_session='.$sessionCookie;
        }
        if ($headers !== []) {
            $request = $request->withHeaders($headers);
        }

        return $request;
    }

    private function masterDataResource(string $resource): string
    {
        if (! in_array($resource, ['categories', 'priorities', 'statuses', 'departments'], true)) {
            abort(404);
        }

        return $resource;
    }

    private function validGoToken(string $token): bool
    {
        return preg_match('/\A[A-Za-z0-9_-]{43}\z/', $token) === 1;
    }

    private function validAdminRBACPage(mixed $result, string $resource): bool
    {
        if (! is_array($result)
            || ! is_array($result['data'] ?? null)
            || ! is_array($result['links'] ?? null)
            || ! is_int($result['total'] ?? null)
            || ! (is_int($result['from'] ?? null) || ($result['from'] ?? null) === null)
            || ! (is_int($result['to'] ?? null) || ($result['to'] ?? null) === null)
            || ! is_int($result['current_page'] ?? null)
            || ! is_int($result['last_page'] ?? null)) {
            return false;
        }

        foreach ($result['data'] as $item) {
            if ($resource === 'users' ? ! $this->validAdminRBACUser($item) : ! $this->validAdminRBACRole($item)) {
                return false;
            }
        }

        return true;
    }

    private function validAdminRBACUser(mixed $user): bool
    {
        return is_array($user)
            && is_int($user['id'] ?? null)
            && is_string($user['name'] ?? null)
            && is_string($user['email'] ?? null)
            && is_array($user['roles'] ?? null)
            && array_filter($user['roles'], fn (mixed $role): bool => ! $this->validAdminRBACRole($role)) === [];
    }

    private function validAdminRBACRole(mixed $role): bool
    {
        return is_array($role)
            && is_int($role['id'] ?? null)
            && is_string($role['name'] ?? null)
            && (! array_key_exists('permissions', $role) || (
                is_array($role['permissions'])
                && array_filter($role['permissions'], static fn (mixed $permission): bool => ! is_array($permission)
                    || ! is_int($permission['id'] ?? null)
                    || ! is_string($permission['name'] ?? null)) === []
            ));
    }

    private function throwAdminRBACValidation(Response $response): void
    {
        if ($response->status() !== 422) {
            return;
        }
        $errors = $response->json('errors');
        if (! is_array($errors)) {
            Log::error('Go backend returned an invalid admin RBAC validation response.');
            abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
        }
        throw ValidationException::withMessages($this->validationMessages($errors));
    }

    /**
     * @param  array<string, mixed>  $data
     * @return array<string, mixed>
     */
    private function withMasterDataActor(array $data): array
    {
        return [
            ...$data,
            'actor_id' => (int) auth()->id(),
            'actor_name' => (string) auth()->user()?->name,
            'ip_address' => (string) request()->ip(),
            'user_agent' => (string) request()->userAgent(),
        ];
    }

    private function send(
        callable $request,
        bool $allowNotFound = false,
        bool $allowValidation = false,
        bool $allowConflict = false,
        bool $allowForbidden = false,
        bool $allowUnauthorized = false,
    ): Response {
        try {
            $response = $request();
        } catch (ConnectionException $exception) {
            Log::warning('Go backend is unavailable.', ['exception' => $exception]);
            abort(503, 'Layanan tiket sementara tidak dapat diakses. Pastikan backend Go sedang berjalan.');
        }

        if ($response->successful()
            || ($allowNotFound && in_array($response->status(), [400, 404], true))
            || ($allowValidation && $response->status() === 422)
            || ($allowConflict && $response->status() === 409)
            || ($allowForbidden && $response->status() === 403)
            || ($allowUnauthorized && $response->status() === 401)) {
            return $response;
        }

        if ($response->status() === 403) {
            $message = $response->json('message');
            abort(
                403,
                is_string($message) && $message !== ''
                    ? $message
                    : 'Anda tidak memiliki izin yang diperlukan untuk mengakses halaman ini.'
            );
        }

        if ($response->status() === 429) {
            $headers = [];
            $retryAfter = $response->header('Retry-After');
            if (is_string($retryAfter) && $retryAfter !== '') {
                $headers['Retry-After'] = $retryAfter;
            }
            abort(429, 'Terlalu banyak permintaan. Silakan coba lagi beberapa saat.', $headers);
        }

        Log::error('Go backend request failed.', ['status' => $response->status()]);
        abort(503, 'Layanan tiket sementara tidak dapat digunakan. Silakan coba kembali.');
    }

    /**
     * @param  array<string, mixed>  $errors
     * @return array<string, array<int, string>>
     */
    private function validationMessages(array $errors): array
    {
        $messages = [];
        foreach ($errors as $field => $message) {
            if (is_string($field) && is_string($message)) {
                $messages[$field] = [$message];
            } elseif (is_string($field) && is_array($message)) {
                $messages[$field] = array_values(array_filter($message, 'is_string'));
            }
        }

        return $messages;
    }
}
