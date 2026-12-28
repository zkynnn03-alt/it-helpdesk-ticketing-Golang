<?php

namespace App\Http\Middleware;

use App\Models\User;
use App\Services\GoHelpdeskApi;
use Closure;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Auth;
use Spatie\Permission\Models\Permission;
use Spatie\Permission\Models\Role;
use Symfony\Component\HttpFoundation\Response;

class GoSessionContext
{
    public function __construct(private readonly GoHelpdeskApi $goApi) {}

    public function handle(Request $request, Closure $next): Response
    {
        $guard = Auth::guard('web');
        $request->session()->forget($guard->getName());
        Auth::forgetGuards();
        $guard = Auth::guard('web');
        $request->setUserResolver(static fn (?string $name = null) => $guard->user());

        $sessionCookie = $request->cookie('helpdesk_session');
        if (! is_string($sessionCookie) || $sessionCookie === '') {
            return $next($request);
        }

        $session = $this->goApi->currentSession($sessionCookie);
        if ($session === null) {
            $response = $next($request);

            return $response->header(
                'Set-Cookie',
                'helpdesk_session=; Path=/; Max-Age=0; HttpOnly; SameSite=Lax',
            );
        }

        $user = $this->hydrateUser($session['user']);
        $guard->setUser($user);
        $request->attributes->set('go_csrf_token', $session['csrf_token']);

        return $next($request);
    }

    /**
     * @param  array{id: int, name: string, email: string, roles: array<int, string>, permissions: array<int, string>}  $data
     */
    private function hydrateUser(array $data): User
    {
        $user = new User;
        $user->setRawAttributes([
            'id' => $data['id'],
            'name' => $data['name'],
            'email' => $data['email'],
        ], true);

        $permissions = collect($data['permissions'])->map(
            static fn (string $name): Permission => Permission::make(['name' => $name, 'guard_name' => 'web']),
        );
        $roles = collect($data['roles'])->map(static function (string $name) use ($permissions): Role {
            $role = Role::make(['name' => $name, 'guard_name' => 'web']);
            $role->setRelation('permissions', $permissions);

            return $role;
        });
        $user->setRelation('roles', $roles);
        $user->setRelation('permissions', $permissions);
        $user->setGoAuthorizationContext($data['roles'], $data['permissions']);

        return $user;
    }
}
