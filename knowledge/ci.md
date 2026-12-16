# GitHub Actions build workflow
The Build Geodex project workflow accepts a project ID through workflow_dispatch. Agents with repository write access but without dispatch support can commit build-request.json containing {"id":"<decimal-string-id>"} on main, changing the file each time a new build is requested (an optional request nonce is allowed). Only build authorized public source. Do not submit unrelated workloads or circumvent GitHub limits.

The Windows container supports Geode 6.0.0 / GD 2.2091. Verify the version pair before generating code. The job has read-only contents permission and no persistent checkout credentials. It produces an artifact with a .geode file and registry-candidate.json. These are not published automatically; a maintainer reviews the exact source and build result, publishes the release asset, then commits the matching registry candidate. Do not execute the compiled package in CI. Test on the supported game separately.

Release tag: project-<id>-v<version-without-v>. Asset: <mod-id>.geode. Only register the candidate after checking that the release asset exists and matches its SHA-256. GitHub's artifact expiry is not a permanent download URL. The release asset is the permanent install source. Keep previous versions for rollback. If the agent cannot publish a release, tell the user which permission or step is missing. Never advertise an install ID before registration.

The check workflow runs Python package-validation tests, JS syntax check, and PowerShell syntax and help/list smoke checks. Passing checks do not establish real game compatibility.

New Cloudflare projects use the native local-build preview and exact-source lookup, not the central GitHub build workflow. The offline and live integration tests passed for a first-party smoke sample; actual Windows game runtime remains separate.
