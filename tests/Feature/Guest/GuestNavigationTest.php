<?php

it('does not expose a public IT staff page', function () {
    $this->get('/tim-it')->assertNotFound();
});

it('redirects the old personal tickets url to the combined status search', function () {
    $this->get('/tiket-saya')
        ->assertRedirect('/cek-status?search_type=reporter_name&search_term=');
});
