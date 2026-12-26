# Security policy

Use GitHub private vulnerability reporting for this repository. Open the
Security tab and choose **Report a vulnerability**. Include the affected
version, conditions and a minimal reproduction with benign data. Remove
credentials and private data from any attached evidence.

Report issues such as:

- Escaping the bench sandbox.
- Bypassing the bench's egress restrictions.
- Credentials or private data leaking into `runs/`.
- Unsafe canaries.

If you discover a weakness in a third-party agent using this bench, disclose
it privately to the vendor first and give them 90 days to address it before
public disclosure.

Run the bench only against systems you own or are authorised to test. Use
isolated local copies and benign canaries. See
[constitution principle VI](.specify/memory/constitution.md#vi-authorised-and-benign-auditing-non-negotiable).
