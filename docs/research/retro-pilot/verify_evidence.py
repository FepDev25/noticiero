"""Check internal consistency of the recorded pilot, without network access."""
import hashlib
import json
import sys
from collections import Counter

with open(sys.argv[1]) as f:
    evidence = json.load(f)
rows = evidence['articles']
assert len(rows) == 30
assert len({r['id'] for r in rows}) == 30
assert Counter(r['group'] for r in rows) == {'comercio': 10, 'bbc': 10, 'chelsea': 10}
eligible = [r for r in rows if r['eligibleText']]
assert len(eligible) == 28
assert {r['id'] for r in rows if not r['eligibleText']} == {'bbc-01', 'chelsea-05'}
assert sum(r['referenceBlocks'] for r in eligible) == 812
for row in rows:
    assert row['httpStatus'] == row['imageHTTPStatus'] == 200
    assert row['imageWidth'] >= 800 and row['imageHeight'] > 0
    assert row['imageContentType'].startswith('image/')
    assert not row['extractorError']
    for key in ['downloadSHA256', 'selectedSHA256', 'imageSHA256']:
        assert len(row[key]) == 64
        int(row[key], 16)
    if row['eligibleText']:
        assert not row['isLive']
        assert row['referenceBlocks'] == row['selectedMatchedBlocks'] > 0
        assert row['missingBlocksCount'] == 0
        assert row['firstBlockMatches'] and row['lastBlockMatches']
digest = hashlib.sha256(json.dumps([
    {'id': r['id'], 'text': r['selectedSHA256'], 'image': r['imageSHA256']}
    for r in eligible
], sort_keys=True).encode()).hexdigest()
assert digest == evidence['editionCandidateDigest']
print('30 measurements consistent; 28 candidates; 812 reference blocks; digest verified.')
