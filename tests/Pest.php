<?php

use Illuminate\Foundation\Testing\RefreshDatabase;
use Illuminate\Http\Client\Request as ClientRequest;
use Illuminate\Http\UploadedFile;
use Illuminate\Support\Facades\Http;
use Tests\TestCase;

/*
|--------------------------------------------------------------------------
| Test Case
|--------------------------------------------------------------------------
|
| The closure you provide to your test functions is always bound to a specific PHPUnit test
| case class. By default, that class is "PHPUnit\Framework\TestCase". Of course, you may
| need to change it using the "pest()" function to bind different classes or traits.
|
*/

pest()->extend(TestCase::class)
    ->use(RefreshDatabase::class)
    ->in('Feature');

/*
|--------------------------------------------------------------------------
| Expectations
|--------------------------------------------------------------------------
|
| When you're writing tests, you often need to check that values meet certain conditions. The
| "expect()" function gives you access to a set of "expectations" methods that you can use
| to assert different things. Of course, you may extend the Expectation API at any time.
|
*/

expect()->extend('toBeOne', function () {
    return $this->toBe(1);
});

/*
|--------------------------------------------------------------------------
| Functions
|--------------------------------------------------------------------------
|
| While Pest is very powerful out-of-the-box, you may have some testing code specific to your
| project that you don't want to repeat in every file. Here you can also expose helpers as
| global functions to help you to reduce the number of lines of code in your test files.
|
*/

function something()
{
    // ..
}

function fakeProofImage(string $filename): UploadedFile
{
    $content = base64_decode(
        'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+/lX8AAAAASUVORK5CYII=',
        true,
    );

    if ($content === false) {
        throw new RuntimeException('Unable to decode the proof image fixture.');
    }

    return UploadedFile::fake()->createWithContent($filename, $content);
}

/**
 * @param  array<int, string>  $permissions
 * @param  array<string, array{status: int, body: array<string, mixed>}>  $responses
 */
function fakeGoRBACApi(array $permissions, array $responses): void
{
    config([
        'services.go_backend.url' => 'http://127.0.0.1:6060',
        'services.go_backend.api_key' => 'internal-test-key',
    ]);

    Http::fake(function (ClientRequest $request) use ($permissions, $responses) {
        $path = (string) parse_url($request->url(), PHP_URL_PATH);
        if ($path === '/api/v1/appearance/colors') {
            return Http::response([
                'status' => ['Open' => '#2563EB', 'In Progress' => '#F59E0B', 'Waiting' => '#7C3AED', 'Resolved' => '#16A34A'],
                'priority' => ['Low' => '#16A34A', 'Medium' => '#EAB308', 'High' => '#EA580C', 'Critical' => '#DC2626'],
                'status_by_id' => [],
                'priority_by_id' => [],
            ]);
        }
        if ($path === '/api/v1/auth/session') {
            return Http::response([
                'user' => [
                    'id' => 7,
                    'name' => 'Budi',
                    'email' => 'budi@example.test',
                    'roles' => ['Superadmin'],
                    'permissions' => $permissions,
                ],
                'csrf_token' => str_repeat('b', 43),
            ]);
        }

        $key = $request->method().' '.$path;
        $response = $responses[$key] ?? null;
        if ($response === null) {
            return Http::response(['error' => 'unconfigured_test_response'], 500);
        }

        return Http::response($response['body'], $response['status']);
    });
}
