#!/usr/bin/env python3
"""Offline CRYPTO-GO-01 document/recorded-evidence checks, not product crypto acceptance.
@contract
@pre Reviewed module/license receipt and compiled reference source are documented
@post Version, source snippet, license, public coverage and recorded outcomes are checked
@err Missing/mismatched evidence or version drift exits nonzero
@inv Does not execute Go, read credentials, open sockets or modify product files
"""
import hashlib
import json
from pathlib import Path
import re

ROOT = Path(__file__).resolve().parents[1]
ADR = ROOT / 'contracts/ADR-M4-GO-ED25519.md'
RECEIPT = ROOT / 'blueprints/evidence/cursor/server-ed25519-dependency-ruling.json'
LICENSE = ROOT / 'licenses/filippo-edwards25519-v1.2.0-LICENSE.txt'


def require(ok, why):
    if not ok:
        raise ValueError(why)


receipt = json.loads(RECEIPT.read_text())
selected = receipt['selected']
require(selected['coordinate'] == 'filippo.io/edwards25519 v1.2.0' and selected['already_indirect_in_server_go_mod'], 'existing dependency selection')
require(not selected['module_runtime_dependencies'] and selected['minimum_go'] == '1.24.0', 'dependency surface')
require(selected['sum'] == 'h1:crnVqOiS4jqYleHd9vaKZ+HKtHfllngJIiOpNpoJsjo=' and selected['license_spdx'] == 'BSD-3-Clause', 'version/checksum/license')
require(receipt['module_files']['v1.2.0.zip'] == {'bytes': 56057, 'sha256': '98f2d3ca9b88daa031b0fb2fb521b7ea386af1fed61b6f445a20bef7fa381c17'}, 'module archive identity')
require(hashlib.sha256(LICENSE.read_bytes()).hexdigest() == receipt['module_files']['LICENSE']['sha256'], 'license copy')
text = ADR.read_text()
code = [s for s in re.findall(r'```go\n(.*?)```', text, re.S) if s.startswith('package edcheck\n')]
require(len(code) == 1 and hashlib.sha256(code[0].encode()).hexdigest() == receipt['reference_source_sha256'], 'compiled reference/doc drift')
require(all(api in code[0] for api in ('SetBytes', 'p.Bytes()', 'NewIdentityPoint', 'MultByCofactor', 'Invert', 'ScalarMult', 'ed25519.Verify')), 'strict policy primitives')
require('math/big' not in code[0] and '26e8958f' not in code[0], 'manual arithmetic/fixture blacklist in production reference')
require(len(set(re.findall(r'\| (GED-\d\d) \|', text))) == 8, 'public product obligations')
observed = receipt['independently_observed']
expected = {'generated_bad_signatures_rejected': 192, 'generated_valid_key_signatures': 64, 'identity_forgery_rejected': 1, 'malformed_keys_rejected': 3, 'mixed_torsion_keys_rejected_despite_nonzero_cofactor': 7, 'noncanonical_aliases_rejected': 1, 'pure_torsion_keys_rejected': 8, 'wrong_messages_rejected': 64, 'wycheproof_invalid_rejected': 63, 'wycheproof_valid_accepted': 88}
require(observed['counts'] == expected and observed['standard_identity_forgery_accepted'] and not observed['strict_identity_forgery_accepted'], 'recorded reference outcomes')
require(not observed['product_or_network_accepted'] and not receipt['production_go_mod_edited_by_architect'] and not receipt['frozen_wire_modified'], 'scope overstated')
require(receipt['upstream_tests']['exit_code'] == 0 and not receipt['upstream_tests']['cache_used_as_result'] and len(receipt['upstream_tests']['packages_passed']) == 2, 'upstream rerun receipt')
require(receipt['wycheproof']['cases'] == 151 and receipt['wycheproof']['json_sha256'] == '752d2ea7d7c6cf4736381b6cbacb61f8182b126ab7cd9b058f00c50084975536', 'fixed public vectors')
mod = (ROOT.parent / 'go.mod').read_text()
versions = re.findall(r'^\s*filippo\.io/edwards25519\s+(\S+)', mod, re.M)
require(versions == ['v1.2.0'], 'selected module drift/duplicate; review required')
require('CRYPTO-GO-01' in (ROOT / 'blueprints/CURSOR-GUI-M4-WIRING-SPEC.md').read_text() and 'CRYPTO-GO-01' in (ROOT / 'contracts/ADR-M4-IDENTITY-BOOTSTRAP.md').read_text(), 'integration authority missing')
print(json.dumps({'status': 'PASS', 'scope': 'Offline documentation and recorded isolated reference/library receipts only; no product or runtime acceptance.', 'recorded_wycheproof_cases': 151, 'recorded_pure_torsion_cases': 8, 'recorded_mixed_torsion_cases': 7, 'public_product_obligations': 8, 'module': selected['coordinate']}, ensure_ascii=False))
