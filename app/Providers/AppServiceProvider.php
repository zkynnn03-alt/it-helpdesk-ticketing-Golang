<?php

namespace App\Providers;

use App\Models\User;
use Carbon\CarbonImmutable;
use Illuminate\Support\Facades\Date;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Gate;
use Illuminate\Support\ServiceProvider;
use Illuminate\Validation\Rules\Password;

class AppServiceProvider extends ServiceProvider
{
    /**
     * Register any application services.
     */
    public function register(): void
    {
        //
    }

    /**
     * Bootstrap any application services.
     */
    public function boot(): void
    {
        $this->registerGates();
        $this->configureDefaults();
    }

    /**
     * Register authorization gates for RBAC.
     */
    protected function registerGates(): void
    {
        Gate::define('manage users', fn (User $user) => $user->hasApplicationPermission('manage users'));
        Gate::define('manage roles', fn (User $user) => $user->hasApplicationPermission('manage roles'));
        Gate::define('view activity log', fn (User $user) => $user->hasApplicationPermission('view activity log'));
        Gate::define('manage master data', fn (User $user) => $user->hasApplicationPermission('manage master data'));
        Gate::define('view reports', fn (User $user) => $user->hasApplicationPermission('view reports'));
        Gate::define('view notifications', fn (User $user) => $user->hasApplicationPermission('view notifications'));
        Gate::define('view tickets', fn (User $user) => $user->hasApplicationPermission('view tickets'));
        Gate::define('edit tickets', fn (User $user) => $user->hasApplicationPermission('edit tickets'));
        Gate::define('delete tickets', fn (User $user) => $user->hasApplicationPermission('delete tickets'));
    }

    /**
     * Configure default behaviors for production-ready applications.
     */
    protected function configureDefaults(): void
    {
        Date::use(CarbonImmutable::class);

        DB::prohibitDestructiveCommands(
            app()->isProduction(),
        );

        Password::defaults(fn (): ?Password => app()->isProduction()
            ? Password::min(12)
                ->mixedCase()
                ->letters()
                ->numbers()
                ->symbols()
                ->uncompromised()
            : null,
        );
    }
}
