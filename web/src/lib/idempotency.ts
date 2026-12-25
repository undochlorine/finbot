export class SubmitKey {
  private key = "";
  private fingerprint = "";

  take(fingerprint: string): string {
    if (this.key === "" || this.fingerprint !== fingerprint) {
      this.key = crypto.randomUUID();
      this.fingerprint = fingerprint;
    }
    return this.key;
  }

  succeed(): void {
    this.key = "";
    this.fingerprint = "";
  }
}

export function submitFingerprint(parts: unknown): string {
  return JSON.stringify(parts);
}
