/**
 * Checks GitHub for a newer published release of dodb.
 */

const LATEST_RELEASE_API = "https://api.github.com/repos/thutil/dodb/releases/latest";

export interface UpdateCheckResult {
  status: "idle" | "checking" | "up-to-date" | "update-available" | "error";
  latestTag?: string;
  releaseUrl?: string;
  errorMessage?: string;
}

interface ParsedVersion {
  numbers: [number, number, number];
  prerelease: boolean;
}

function parseVersion(version: string): ParsedVersion | null {
  const m = /^v?\.?(\d+)\.(\d+)\.(\d+)(-.+)?$/i.exec(version.trim());
  if (!m) return null;
  return {
    numbers: [Number(m[1]), Number(m[2]), Number(m[3])],
    prerelease: m[4] !== undefined,
  };
}

/** False for development builds such as "0.0.0-dev", which should not be nagged. */
export function isReleaseVersion(version: string): boolean {
  const parsed = parseVersion(version);
  return parsed !== null && !parsed.prerelease;
}

/**
 * Positive when a is newer than b, negative when older, 0 when equal, and null
 * when either is not a version. A prerelease sorts before its release.
 */
export function compareVersions(a: string, b: string): number | null {
  const left = parseVersion(a);
  const right = parseVersion(b);
  if (!left || !right) return null;
  for (let i = 0; i < 3; i++) {
    const diff = left.numbers[i] - right.numbers[i];
    if (diff !== 0) return diff;
  }
  return Number(right.prerelease) - Number(left.prerelease);
}

/**
 * Compares currentVersion with the latest published release.
 *
 * Releases rather than tags: the tag list is not in version order and includes
 * a mistyped v4.0.8. Drafts and prereleases are excluded by GitHub. Never
 * throws; a failure is reported as status "error".
 */
export async function checkForUpdate(currentVersion: string): Promise<UpdateCheckResult> {
  try {
    const res = await fetch(LATEST_RELEASE_API, {
      headers: { Accept: "application/vnd.github+json" },
    });
    if (!res.ok) throw new Error(`GitHub API error: ${res.status}`);

    const release = await res.json();
    const latestTag = String(release?.tag_name ?? "");
    const order = compareVersions(latestTag, currentVersion);
    if (order === null) {
      throw new Error(`Cannot compare "${latestTag}" with "${currentVersion}"`);
    }
    if (order <= 0) return { status: "up-to-date", latestTag };

    return {
      status: "update-available",
      latestTag,
      releaseUrl:
        release.html_url || `https://github.com/thutil/dodb/releases/tag/${latestTag}`,
    };
  } catch (err: any) {
    return { status: "error", errorMessage: err?.message || "Check failed" };
  }
}
