#!/usr/bin/env python3
"""Validate ingestion interpolation and port boundaries without a daemon or deployment."""
import json
import os
from pathlib import Path
import re
import subprocess

ROOT = Path(__file__).resolve().parents[1]

def compose(files, envfile, settings, profile=False):
    env = os.environ.copy()
    env.update(settings)
    args = ['docker', 'compose', '--env-file', envfile]
    for file in files:
        args += ['-f', file]
    if profile:
        args += ['--profile', 'storage-demo']
    result = subprocess.run(args + ['config', '--format', 'json'], cwd=ROOT, env=env,
                            capture_output=True, text=True, check=True)
    return json.loads(result.stdout)['services']

def boundary(services, swarm=False):
    for name in ('watchtower', 'collections'):
        service = services[name]
        assert not service.get('ports'), 'application port published'
        labels = service['deploy']['labels'] if swarm else service['labels']
        assert labels['caddy.route.5_reverse_proxy'] == '{{upstreams 8080}}'
        assert not any('8082' in value for value in labels.values()), 'private listener in proxy labels'
        assert 'postgres/' + name + '/uri' in service['environment']['POSTGRES_URI_FROM']

for port in ('8080', '9087'):
    for legacy, profile in ((False, False), (False, True), (True, False)):
        files = ['docker-compose.yml'] + (['docker-compose.none.yml'] if legacy else [])
        services = compose(files, '.env.example', {'LOCAL_PORT': port}, profile)
        boundary(services)
        c, w = (services[name]['environment'] for name in ('collections', 'watchtower'))
        assert str(c['INGEST_PORT']) == '8082'
        assert json.loads(c['INGEST_CLIENTS']) == {'watchtower': f'http://watchtower.localhost:{port}'}
        assert w['COLLECTIONS_ORIGIN'] == f'http://collections.localhost:{port}'
        assert w['COLLECTIONS_INGEST_ORIGIN'] == 'http://collections:8082'

stack = ROOT / 'infra/docker-stack.yml'
settings = {key: 'validation' for key in re.findall(r'\$\{([A-Z_]+):\?', stack.read_text())}
settings['CADDY_IMAGE'] = 'ghcr.io/razzie-cloud/caddy:validation'
for domain in ('razzie.cloud', 'custom.example'):
    for enabled in (False, True):
        pair = {'COLLECTIONS_INGEST_PORT': '8082' if enabled else '',
                'COLLECTIONS_INGEST_CLIENTS': json.dumps({'watchtower': f'https://watchtower.{domain}'}) if enabled else '',
                'WATCHTOWER_COLLECTIONS_ORIGIN': f'https://collections.{domain}' if enabled else '',
                'WATCHTOWER_COLLECTIONS_INGEST_ORIGIN': 'http://collections:8082' if enabled else ''}
        services = compose(['infra/docker-stack.yml'], 'infra/.env.example', settings | pair | {'DOMAIN': domain})
        boundary(services, True)
        c, w = (services[name]['environment'] for name in ('collections', 'watchtower'))
        assert c['ORIGIN'] == f'https://collections.{domain}'
        assert w['ORIGIN'] == f'https://watchtower.{domain}'
        assert (c.get('INGEST_PORT') or '') == pair['COLLECTIONS_INGEST_PORT']
        assert (c.get('INGEST_CLIENTS') or '') == pair['COLLECTIONS_INGEST_CLIENTS']
        assert (w.get('COLLECTIONS_ORIGIN') or '') == pair['WATCHTOWER_COLLECTIONS_ORIGIN']
        assert (w.get('COLLECTIONS_INGEST_ORIGIN') or '') == pair['WATCHTOWER_COLLECTIONS_INGEST_ORIGIN']
print('Ingestion configuration: local/default/storage-demo/legacy and disabled/enabled Swarm checks passed.')
