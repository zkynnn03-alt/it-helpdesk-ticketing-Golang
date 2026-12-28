<?php

namespace App\Models;

use Database\Factories\UserFactory;
use Illuminate\Contracts\Auth\MustVerifyEmail;
use Illuminate\Database\Eloquent\Attributes\Fillable;
use Illuminate\Database\Eloquent\Attributes\Hidden;
use Illuminate\Database\Eloquent\Factories\HasFactory;
use Illuminate\Foundation\Auth\User as Authenticatable;
use Illuminate\Notifications\Notifiable;
use Illuminate\Support\Carbon;
use Spatie\Permission\Traits\HasRoles;

/**
 * @property int $id
 * @property string $name
 * @property string $email
 * @property Carbon|null $email_verified_at
 * @property string $password
 * @property string|null $remember_token
 * @property Carbon|null $created_at
 * @property Carbon|null $updated_at
 */
#[Fillable(['name', 'email', 'password'])]
#[Hidden(['password', 'remember_token'])]
class User extends Authenticatable implements MustVerifyEmail
{
    /** @use HasFactory<UserFactory> */
    use HasFactory, HasRoles, Notifiable;

    /**
     * @var array<int, string>|null
     */
    private ?array $goRoles = null;

    /**
     * @var array<int, string>|null
     */
    private ?array $goPermissions = null;

    /**
     * @param  array<int, string>  $roles
     * @param  array<int, string>  $permissions
     */
    public function setGoAuthorizationContext(array $roles, array $permissions): void
    {
        $this->goRoles = $roles;
        $this->goPermissions = $permissions;
    }

    public function hasApplicationRole(string|array $roles): bool
    {
        if ($this->goRoles !== null) {
            foreach ((array) $roles as $role) {
                if (in_array($role, $this->goRoles, true)) {
                    return true;
                }
            }

            return false;
        }

        return $this->hasAnyRole((array) $roles);
    }

    public function hasApplicationPermission(string $permission): bool
    {
        if ($this->goPermissions !== null) {
            return in_array($permission, $this->goPermissions, true);
        }

        return $this->hasPermissionTo($permission);
    }

    /**
     * @return array<int, string>
     */
    public function applicationRoleNames(): array
    {
        return $this->goRoles ?? $this->getRoleNames()->all();
    }

    /**
     * @return array<int, string>
     */
    public function applicationPermissionNames(): array
    {
        return $this->goPermissions ?? $this->getAllPermissions()->pluck('name')->all();
    }

    /**
     * Get the attributes that should be cast.
     *
     * @return array<string, string>
     */
    protected function casts(): array
    {
        return [
            'email_verified_at' => 'datetime',
            'password' => 'hashed',
        ];
    }
}
