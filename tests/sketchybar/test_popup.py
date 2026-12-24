import json
import os
from pathlib import Path
import subprocess
import tempfile
import unittest


DOTBIN = os.environ.get('DOTBIN', str(Path.home() / '.local/bin/dotbin'))
FAKE_SKETCHYBAR = '''#!/bin/sh
if [ "$1" = --query ]; then
  cat "$HOME/query.json"
else
  printf '%s\\n' "$@" >> "$HOME/commands"
fi
'''


class PopupCacheTests(unittest.TestCase):
    def render_with_cached_rows(self, items):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            cache = root / '.cache/sketchybar'
            cache.mkdir(parents=True)
            (cache / 'popup.media').write_text('MEDIA\n_\tSong\twhite\t')
            (root / 'query.json').write_text(json.dumps({'popup': {'items': items}}))
            fake = root / 'sketchybar'
            fake.write_text(FAKE_SKETCHYBAR)
            fake.chmod(0o755)
            env = {'HOME': str(root), 'PATH': f'{root}:/usr/bin:/bin'}
            subprocess.run([DOTBIN, 'bar', 'rows', 'media', 'MEDIA'], input='_\tSong\twhite\t', text=True, env=env, check=True)
            log = root / 'commands'
            return log.read_text().splitlines() if log.exists() else []

    def test_reload_rebuilds_missing_rows_even_when_content_is_cached(self):
        commands = self.render_with_cached_rows([])
        self.assertIn('--add', commands)
        self.assertIn('media.p.0', commands)

    def test_existing_unchanged_popup_is_left_alone(self):
        commands = self.render_with_cached_rows([
            'media.p.a', 'media.p.t', 'media.p.g', 'media.p.0', 'media.p.z',
        ])
        self.assertEqual(commands, [])

    def test_extra_caller_item_does_not_force_a_rebuild(self):
        commands = self.render_with_cached_rows([
            'media.p.a', 'media.p.t', 'media.p.g', 'media.slider', 'media.p.0', 'media.p.z',
        ])
        self.assertEqual(commands, [])


if __name__ == '__main__':
    unittest.main()
