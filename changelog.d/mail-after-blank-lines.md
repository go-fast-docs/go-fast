- **A message or a mailbox that begins with blank lines is recognised by
  its content**, as go-fast-email v0.16.0 reads it. Without the ending
  `.eml` or `.mbox` such a file was not taken for mail.
  - `TestDetect` has one of each; both failed before the change.
