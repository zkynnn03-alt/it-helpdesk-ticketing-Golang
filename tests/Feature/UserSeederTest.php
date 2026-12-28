<?php

use App\Models\User;
use Database\Seeders\UserSeeder;
use Illuminate\Support\Facades\Hash;

test('user seeder creates the documented default admin credentials', function () {
    $this->seed(UserSeeder::class);

    $admin = User::where('email', 'admin@helpdesk.local')->firstOrFail();

    expect(Hash::check('password123', $admin->password))->toBeTrue();
});
