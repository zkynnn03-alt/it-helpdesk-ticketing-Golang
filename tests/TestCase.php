<?php

namespace Tests;

use App\Models\User;
use App\Support\AppearanceColors;
use Illuminate\Foundation\Testing\TestCase as BaseTestCase;
use Illuminate\Http\Client\Request as ClientRequest;
use Illuminate\Support\Facades\Cache;
use Illuminate\Support\Facades\Http;
use Laravel\Fortify\Features;

abstract class TestCase extends BaseTestCase
{
    /**
     * @var array<string, array{id: int, name: string, email: string, roles: array<int, string>, permissions: array<int, string>}>
     */
    private static array $goTestSessions = [];

    protected function setUp(): void
    {
        parent::setUp();

        self::$goTestSessions = [];
        config([
            'services.go_backend.url' => 'http://127.0.0.1:6060',
            'services.go_backend.api_key' => 'internal-test-key',
        ]);
        Cache::forever(AppearanceColors::CACHE_KEY, [
            ...AppearanceColors::defaults(),
            'status_by_id' => [],
            'priority_by_id' => [],
        ]);
        Http::fake(function (ClientRequest $request) {
            if ($request->url() !== 'http://127.0.0.1:6060/api/v1/auth/session') {
                return null;
            }

            $cookie = $request->header('Cookie')[0] ?? '';
            if (! preg_match('/(?:^|;\s*)helpdesk_session=([A-Za-z0-9_-]{43})(?:;|$)/', $cookie, $matches)) {
                return null;
            }

            $user = self::$goTestSessions[$matches[1]] ?? null;
            if ($user === null) {
                return null;
            }

            return Http::response([
                'user' => $user,
                'csrf_token' => str_repeat('b', 43),
            ]);
        });
    }

    public function actingAs($user, $guard = null): static
    {
        parent::actingAs($user, $guard);

        if ($user instanceof User) {
            $token = rtrim(strtr(base64_encode(random_bytes(32)), '+/', '-_'), '=');
            self::$goTestSessions[$token] = [
                'id' => (int) $user->getKey(),
                'name' => (string) $user->name,
                'email' => (string) $user->email,
                'roles' => $user->getRoleNames()->values()->all(),
                'permissions' => $user->getAllPermissions()->pluck('name')->values()->all(),
            ];
            $this->withUnencryptedCookie('helpdesk_session', $token);
            $this->withCredentials();
        }

        return $this;
    }

    public function actingAsLaravelOnly(User $user, $guard = null): static
    {
        parent::actingAs($user, $guard);
        $this->withUnencryptedCookie('helpdesk_session', '');

        return $this;
    }

    protected function skipUnlessFortifyHas(string $feature, ?string $message = null): void
    {
        if (! Features::enabled($feature)) {
            $this->markTestSkipped($message ?? "Fortify feature [{$feature}] is not enabled.");
        }
    }
}
