import os
import re
import time
import json
import logging
from typing import Optional
import requests
import xml.etree.ElementTree as ET

logging.basicConfig(level=logging.INFO, format='[ai-suggester] %(levelname)s: %(message)s')


def get_code_snippet(file_path, line_number, context_lines=5, max_chars=4000):
    """Extracts a code snippet from a file with bounds and basic redaction."""
    if not os.path.exists(file_path):
        raise FileNotFoundError(file_path)

    with open(file_path, 'r', encoding='utf-8', errors='ignore') as f:
        lines = f.readlines()

    start = max(0, line_number - context_lines - 1)
    end = min(len(lines), line_number + context_lines)

    snippet_lines = []
    for i in range(start, end):
        snippet_lines.append(f"{i+1}: {lines[i].rstrip()}")

    snippet = "\n".join(snippet_lines)
    snippet = redact_potential_secrets(snippet)

    if len(snippet) > max_chars:
        snippet = snippet[:max_chars] + "\n...TRUNCATED..."

    return snippet


def redact_potential_secrets(text):
    """Simple heuristic to redact lines that look like secrets (key=val, API_KEY, SECRET)."""
    redacted = []
    secret_patterns = re.compile(r"(?i)(password|passwd|secret|api[_-]?key|token|access[_-]?key|aws_secret)")
    for line in text.splitlines():
        if secret_patterns.search(line) and ("=" in line or ":" in line or "\"" in line):
            redacted.append(re.sub(r"(?<=[:=\"]).*", " ********", line))
        else:
            redacted.append(line)
    return "\n".join(redacted)

    # text as


def _request_with_retries(url, headers=None, json=None, timeout=30, max_retries=3):
    backoff = 1
    for attempt in range(1, max_retries + 1):
        try:
            resp = requests.post(url, headers=headers, json=json, timeout=timeout)
            if resp.status_code in (429, 502, 503, 504):
                logging.warning("Transient error %s, attempt %d/%d", resp.status_code, attempt, max_retries)
                time.sleep(backoff)
                backoff *= 2
                continue
            resp.raise_for_status()
            return resp
        except requests.RequestException as e:
            logging.warning("Request failed (attempt %d/%d): %s", attempt, max_retries, e)
            if attempt == max_retries:
                raise
            time.sleep(backoff)
            backoff *= 2


def _get_with_retries(url, headers=None, timeout=30, max_retries=3):
    backoff = 1
    for attempt in range(1, max_retries + 1):
        try:
            resp = requests.get(url, headers=headers, timeout=timeout)
            if resp.status_code in (429, 502, 503, 504):
                logging.warning("Transient GET error %s, attempt %d/%d", resp.status_code, attempt, max_retries)
                time.sleep(backoff)
                backoff *= 2
                continue
            resp.raise_for_status()
            return resp
        except requests.RequestException as e:
            logging.warning("GET failed (attempt %d/%d): %s", attempt, max_retries, e)
            if attempt == max_retries:
                raise
            time.sleep(backoff)
            backoff *= 2


def _resolve_repo_file(filename: str, hint_dirs: list) -> Optional[str]:
    """Try locating filename by trying as-is and under hint directories."""
    if not filename:
        return None
    norm = filename.replace("\\", "/")
    candidates = [norm]
    for d in hint_dirs:
        if not d:
            continue
        d = d.replace("\\", "/")
        candidates.append(os.path.normpath(os.path.join(d, norm)))
    # Also try from repo root and known monorepo prefix
    repo_root = os.getcwd()
    candidates.append(os.path.normpath(os.path.join(repo_root, norm)))
    candidates.append(os.path.normpath(os.path.join(repo_root, "application", "backend", "src", norm)))
    for c in candidates:
        if os.path.exists(c):
            return c
    return None

    # repo_root = os.getcwd()
    # candidates.append(os.path.normpath(os.path.join(repo_root, norm)))
    # candidates.append(os.path.normpath(os.path.join(repo_root, "application", "backend", "src", norm)))
    # for c in candidates:
    #     if os.path.exists(c):
    #         return c
    # return None


def _get_mr_diff_refs(project_id: str, merge_request_iid: str, token: str, server_base: str):
    """Fetch MR diff_refs (base_sha, start_sha, head_sha) to anchor inline comments reliably."""
    api_base = server_base.rstrip('/') + '/api/v4'
    url = f"{api_base}/projects/{project_id}/merge_requests/{merge_request_iid}"
    # Prefer appropriate header for CI_JOB_TOKEN; fallback to PRIVATE-TOKEN
    headers = {}
    ci_job_token = os.environ.get('CI_JOB_TOKEN')
    if token and ci_job_token and token == ci_job_token:
        headers['JOB-TOKEN'] = token
    else:
        headers['PRIVATE-TOKEN'] = token
    try:
        resp = _get_with_retries(url, headers=headers)
        data = resp.json()
        return (data.get('diff_refs') or {}).copy()
    except Exception as e:
        logging.warning('Failed to fetch diff_refs: %s', e)
        return {}

def _get_mr_changed_paths(project_id: str, merge_request_iid: str, token: str, server_base: str) -> set:
    """Return a set of repo-relative paths changed in this MR (new_path preferred)."""
    api_base = server_base.rstrip('/') + '/api/v4'
    url = f"{api_base}/projects/{project_id}/merge_requests/{merge_request_iid}/changes"
    headers = {}
    ci_job_token = os.environ.get('CI_JOB_TOKEN')
    if token and ci_job_token and token == ci_job_token:
        headers['JOB-TOKEN'] = token
    else:
        headers['PRIVATE-TOKEN'] = token
    try:
        resp = _get_with_retries(url, headers=headers)
        data = resp.json() or {}
        changes = data.get('changes') or []
        paths = set()
        for ch in changes:
            p = ch.get('new_path') or ch.get('old_path')
            if p:
                paths.add(p)
        return paths
    except Exception as e:
        logging.warning('Failed to fetch MR changes: %s', e)
        return set()


def _parse_unidiff_changed_lines(diff_text: str) -> set:
    """Parse GitLab unidiff and return set of line numbers on the new side that changed.
    We collect lines marked with '+' and their positions based on @@ -a,b +c,d @@ hunks.
    Context (' '), removed ('-') lines are ignored. New file header markers are skipped.
    """
    changed = set()
    if not diff_text:
        return changed
    hunk_new_line = None
    for raw_line in diff_text.splitlines():
        if raw_line.startswith('@@'):
            # Example: @@ -23,7 +23,9 @@
            m = re.search(r"\+([0-9]+)(?:,([0-9]+))?", raw_line)
            if m:
                try:
                    hunk_new_line = int(m.group(1))
                except Exception:
                    hunk_new_line = None
            else:
                hunk_new_line = None
            continue
        if hunk_new_line is None:
            continue
        if raw_line.startswith(' '):
            hunk_new_line += 1
            continue
        if raw_line.startswith('-'):
            # removed from old; does not advance new line
            continue
        if raw_line.startswith('+'):
            changed.add(hunk_new_line)
            hunk_new_line += 1
            continue
        # For safety, advance on unknown text
        hunk_new_line += 1
    return changed


def _get_mr_changed_line_map(project_id: str, merge_request_iid: str, token: str, server_base: str) -> dict:
    """Return mapping: new_path -> set of changed new_line numbers for this MR."""
    api_base = server_base.rstrip('/') + '/api/v4'
    url = f"{api_base}/projects/{project_id}/merge_requests/{merge_request_iid}/changes"
    headers = {}
    ci_job_token = os.environ.get('CI_JOB_TOKEN')
    if token and ci_job_token and token == ci_job_token:
        headers['JOB-TOKEN'] = token
    else:
        headers['PRIVATE-TOKEN'] = token
    result = {}
    try:
        resp = _get_with_retries(url, headers=headers)
        data = resp.json() or {}
        changes = data.get('changes') or []
        for ch in changes:
            new_path = ch.get('new_path') or ch.get('old_path')
            diff_txt = ch.get('diff') or ''
            if new_path:
                result[new_path] = _parse_unidiff_changed_lines(diff_txt)
    except Exception as e:
        logging.warning('Failed to fetch/parse MR changed lines: %s', e)
    return result

def get_openai_suggestion(code_snippet, message):
    """Gets a code suggestion from the OpenAI API (chat completions)."""
    api_key = os.environ.get('OPENAI_API_KEY')
    if not api_key:
        raise EnvironmentError('OPENAI_API_KEY not set in environment')

    primary_model = os.environ.get('OPENAI_MODEL', 'gpt-4o')
    fallback_model = os.environ.get('OPENAI_FALLBACK_MODEL', 'gpt-4o-mini')
    api_base = os.environ.get('OPENAI_API_BASE', 'https://api.openai.com')

    headers = {
        "Authorization": f"Bearer {api_key}",
        "Content-Type": "application/json"
    }

    prompt = (
        "You are reviewing a code issue and must output ONLY the corrected replacement lines. "
        "Do not include explanations or markdown/code fences.\n\n"
        f"Error message: {message}\n\nCode:\n{code_snippet}"
    )

    def _call(model_name: str):
        data = {
            "model": model_name,
            "messages": [
                {"role": "system", "content": "Return only the exact replacement code, no explanations, no backticks."},
                {"role": "user", "content": prompt}
            ],
            "temperature": 0.0,
            "max_tokens": int(os.environ.get('OPENAI_MAX_TOKENS', '512')),
        }
        url = f"{api_base.rstrip('/')}/v1/chat/completions"
        resp = _request_with_retries(url, headers=headers, json=data)
        payload = resp.json()
        return payload.get("choices", [])[0].get("message", {}).get("content", "").strip()

    try:
        return _call(primary_model)
    except Exception as e:
        logging.warning("Primary model '%s' failed: %s. Trying fallback '%s'", primary_model, e, fallback_model)
        return _call(fallback_model)


def _extract_replacement_text(s: str) -> str:
    """Extract code-only suggestion from model output.
    - Prefer ```suggestion blocks
    - Else take first fenced code block
    - Else strip leading prose and keep likely code lines
    """
    # 1) ```suggestion block
    m = re.search(r"```suggestion\n([\s\S]*?)\n```", s, re.IGNORECASE)
    if m:
        return m.group(1).strip()
    # 2) any fenced code block
    m = re.search(r"```[a-zA-Z0-9+\-_.]*\n([\s\S]*?)\n```", s)
    if m:
        return m.group(1).strip()
    # 3) Heuristic: drop lines that look like prose
    lines = [ln for ln in s.splitlines() if ln.strip() and not re.match(r"^[A-Za-z].*:\s*$", ln.strip())]
    # Avoid including backticks
    lines = [ln for ln in lines if '```' not in ln]
    return "\n".join(lines).strip()


def post_gitlab_comment(project_id, merge_request_iid, filename, line, suggestion):
    """Posts a comment to a GitLab merge request using the CI server URL when available."""
    gitlab_token = os.environ.get('AI_GITLAB_TOKEN') or os.environ.get('GITLAB_TOKEN') or os.environ.get('CI_JOB_TOKEN')
    if not gitlab_token:
        raise EnvironmentError('GITLAB_TOKEN or CI_JOB_TOKEN not set in environment')

    server = os.environ.get('CI_SERVER_URL', os.environ.get('GITLAB_API_URL', 'https://gitlab.com'))
    api_base = server.rstrip('/') + '/api/v4'
    discussion_url = f"{api_base}/projects/{project_id}/merge_requests/{merge_request_iid}/discussions"

    # Choose correct header depending on token type
    headers = {}
    ci_job_token = os.environ.get('CI_JOB_TOKEN')
    if gitlab_token and ci_job_token and gitlab_token == ci_job_token:
        headers["JOB-TOKEN"] = gitlab_token
    else:
        headers["PRIVATE-TOKEN"] = gitlab_token

    # Ensure all required SHAs are provided for a valid text position
    diff_refs = _get_mr_diff_refs(project_id, merge_request_iid, gitlab_token, server)
    base_sha = diff_refs.get('base_sha') or os.environ.get("CI_MERGE_REQUEST_DIFF_BASE_SHA")
    start_sha = diff_refs.get('start_sha') or os.environ.get("CI_MERGE_REQUEST_SOURCE_BRANCH_SHA") or os.environ.get("CI_COMMIT_SHA")
    head_sha = diff_refs.get('head_sha') or os.environ.get("CI_COMMIT_SHA") or start_sha

    position = {
        "position_type": "text",
        "base_sha": base_sha,
        "start_sha": start_sha,
        "head_sha": head_sha,
        "new_path": filename,
        "new_line": line
    }

    replacement = _extract_replacement_text(suggestion)
    # Hard cap to avoid overly large suggestions
    if len(replacement) > 3000:
        replacement = replacement[:3000] + "\n...TRUNCATED..."

    body = "**AI Code Suggestion:**\n\n" + "```suggestion\n" + replacement + "\n```"

    data = {"body": body, "position": position}

    try:
        _request_with_retries(discussion_url, headers=headers, json=data)
        return
    except Exception as e:
        # Fallback: post a general discussion (non-inline) so the suggestion is still visible
        logging.warning('Inline comment failed for %s:%s: %s, posting general note instead', filename, line, e)
        general = {
            "body": f"**AI Code Suggestion (could not anchor to diff at {filename}:{line}):**\n\n```suggestion\n{replacement}\n```"
        }
        _request_with_retries(discussion_url, headers=headers, json=general)


def post_gitlab_general_comment(project_id, merge_request_iid, filename, line, suggestion):
    """Always post a general (non-inline) MR note with the suggestion."""
    gitlab_token = os.environ.get('AI_GITLAB_TOKEN') or os.environ.get('GITLAB_TOKEN') or os.environ.get('CI_JOB_TOKEN')
    if not gitlab_token:
        raise EnvironmentError('GITLAB_TOKEN or CI_JOB_TOKEN not set in environment')
    server = os.environ.get('CI_SERVER_URL', os.environ.get('GITLAB_API_URL', 'https://gitlab.com'))
    api_base = server.rstrip('/') + '/api/v4'
    discussion_url = f"{api_base}/projects/{project_id}/merge_requests/{merge_request_iid}/discussions"
    headers = {}
    ci_job_token = os.environ.get('CI_JOB_TOKEN')
    if gitlab_token and ci_job_token and gitlab_token == ci_job_token:
        headers["JOB-TOKEN"] = gitlab_token
    else:
        headers["PRIVATE-TOKEN"] = gitlab_token
    replacement = _extract_replacement_text(suggestion)
    if len(replacement) > 3000:
        replacement = replacement[:3000] + "\n...TRUNCATED..."
    body = f"**AI Code Suggestion (outside diff at {filename}:{line}):**\n\n```suggestion\n{replacement}\n```"
    _request_with_retries(discussion_url, headers=headers, json={"body": body})


def _parse_checkstyle_with_recover(path: str):
    """Parse Checkstyle XML; attempt to sanitize invalid bare ampersands and retry."""
    try:
        return ET.parse(path).getroot()
    except ET.ParseError:
        pass
    try:
        with open(path, "r", encoding="utf-8", errors="ignore") as f:
            raw = f.read()
        # Remove leading BOM and any non-XML preamble before the first tag
        raw = raw.lstrip('\ufeff')
        sanitized = re.sub(r"&(?!lt;|gt;|amp;|quot;|apos;|#\d+;)", "&amp;", raw)
        first_tag = sanitized.find('<')
        if first_tag > 0:
            sanitized = sanitized[first_tag:]
        return ET.fromstring(sanitized)
    except Exception as e:
        logging.error('Failed to sanitize/parse XML report %s: %s', path, e)
        return None


def process_golangci_json(report_path, changed_paths: Optional[set] = None, changed_line_map: Optional[dict] = None):
    """Process golangci-lint JSON and post suggestions."""
    logging.info('Processing golangci-lint JSON: %s', report_path)
    try:
        with open(report_path, 'r', encoding='utf-8', errors='ignore') as f:
            data = json.load(f)
    except Exception as e:
        logging.error('Failed to read/parse JSON %s: %s', report_path, e)
        return

    issues = data.get('Issues') or data.get('issues') or []
    report_dir = os.path.dirname(report_path)
    hint_dirs = [
        report_dir,
        os.path.join(os.getcwd(), 'application', 'backend', 'src'),
    ]
    for it in issues:
        pos = it.get('Pos') or it.get('pos') or {}
        filename = pos.get('Filename') or pos.get('filename')
        line = pos.get('Line') or pos.get('line') or 1
        message = it.get('Text') or it.get('text') or ''
        try:
            line = int(line)
        except Exception:
            line = 1

        if not filename:
            continue

        # Resolve to a concrete path
        resolved = filename
        if not os.path.isabs(resolved):
            resolved = _resolve_repo_file(filename, hint_dirs)
        # If still unresolved and absolute, try relativizing
        if not resolved and os.path.isabs(filename):
            rel = os.path.relpath(filename, start=os.getcwd())
            if os.path.exists(rel):
                resolved = rel
        if not resolved:
            logging.warning('Could not resolve file path %s (hints: %s)', filename, hint_dirs)
            continue

        try:
            code_snippet = get_code_snippet(resolved, line)
        except Exception as e:
            logging.warning('Could not read file %s: %s', resolved, e)
            continue

        try:
            suggestion = get_openai_suggestion(code_snippet, message)
        except Exception as e:
            logging.warning('OpenAI suggestion failed for %s:%s: %s', resolved, line, e)
            continue

        try:
            rel_for_gitlab = os.path.relpath(resolved, start=os.getcwd())
            # Only inline when the exact file is in MR and the line is part of the diff
            if changed_paths and rel_for_gitlab not in changed_paths:
                logging.info('Skip (not in MR diff): %s', rel_for_gitlab)
            else:
                lines = (changed_line_map or {}).get(rel_for_gitlab)
                if lines and line in lines:
                    post_gitlab_comment(os.environ['CI_PROJECT_ID'], os.environ['CI_MERGE_REQUEST_IID'], rel_for_gitlab, line, suggestion)
                else:
                    post_gitlab_general_comment(os.environ['CI_PROJECT_ID'], os.environ['CI_MERGE_REQUEST_IID'], rel_for_gitlab, line, suggestion)
                logging.info('Posted suggestion for %s:%s', rel_for_gitlab, line)
        except Exception as e:
            logging.warning('Failed to post GitLab comment for %s:%s: %s', resolved, line, e)


def process_checkstyle_report(report_path, changed_paths: Optional[set] = None, changed_line_map: Optional[dict] = None):
    """Processes a checkstyle report and posts suggestions."""
    logging.info('Processing report: %s', report_path)
    if not os.path.exists(report_path):
        logging.warning('Report not found: %s', report_path)
        return
    # skip empty files
    if os.path.getsize(report_path) == 0:
        logging.warning('Report %s is empty; skipping.', report_path)
        return
    root = _parse_checkstyle_with_recover(report_path)
    if root is None:
        return

    for file_element in root.findall('file'):
        filename = file_element.get('name')
        for error in file_element.findall('error'):
            try:
                line = int(error.get('line'))
            except (TypeError, ValueError):
                line = 1
            message = error.get('message') or ''

            # Normalize filename: check if path is relative to repo
            if filename and filename.startswith('/'):  # absolute path -> try to relativize
                rel = os.path.relpath(filename, start=os.getcwd())
                if os.path.exists(rel):
                    filename = rel

            try:
                code_snippet = get_code_snippet(filename, line)
            except Exception as e:
                logging.warning('Could not read file %s: %s', filename, e)
                continue

            try:
                suggestion = get_openai_suggestion(code_snippet, message)
            except Exception as e:
                logging.warning('OpenAI suggestion failed for %s:%s: %s', filename, line, e)
                continue

            try:
                if changed_paths and filename not in changed_paths:
                    logging.info('Skip (not in MR diff): %s', filename)
                else:
                    lines = (changed_line_map or {}).get(filename)
                    if lines and line in lines:
                        post_gitlab_comment(os.environ['CI_PROJECT_ID'], os.environ['CI_MERGE_REQUEST_IID'], filename, line, suggestion)
                    else:
                        post_gitlab_general_comment(os.environ['CI_PROJECT_ID'], os.environ['CI_MERGE_REQUEST_IID'], filename, line, suggestion)
                    logging.info('Posted suggestion for %s:%s', filename, line)
            except Exception as e:
                logging.warning('Failed to post GitLab comment for %s:%s: %s', filename, line, e)


if __name__ == "__main__":
    # Quick guard: skip entirely if API key is not present to avoid noisy failures.
    if not os.environ.get('OPENAI_API_KEY'):
        logging.info('OPENAI_API_KEY not set. Skipping AI suggestions job.')
        raise SystemExit(0)

    # The CI writes lint reports; consume Go JSON (robust) and ESLint Checkstyle.
    candidates = [
        "application/backend/src/golangci-lint-report.json",
        "application/frontend/eslint-report.checkstyle",
    ]
    found = False
    processed = 0
    posted = 0
    # Gather MR change set to prefer inline-anchorable suggestions
    changed_paths = set()
    try:
        proj = os.environ.get('CI_PROJECT_ID')
        mr = os.environ.get('CI_MERGE_REQUEST_IID')
        server = os.environ.get('CI_SERVER_URL', os.environ.get('GITLAB_API_URL', 'https://gitlab.com'))
        tok = os.environ.get('AI_GITLAB_TOKEN') or os.environ.get('GITLAB_TOKEN') or os.environ.get('CI_JOB_TOKEN')
        if proj and mr and tok:
            changed_paths = _get_mr_changed_paths(proj, mr, tok, server)
            changed_line_map = _get_mr_changed_line_map(proj, mr, tok, server)
            if changed_paths:
                logging.info('Loaded %d changed path(s) from MR.', len(changed_paths))
            if changed_line_map:
                logging.info('Loaded changed line information for %d file(s).', len(changed_line_map))
    except Exception as e:
        logging.warning('Unable to load MR changes: %s', e)
        changed_line_map = {}
    for p in candidates:
        if os.path.exists(p):
            found = True
            try:
                if p.endswith('.json'):
                    process_golangci_json(p, changed_paths, changed_line_map)
                else:
                    process_checkstyle_report(p, changed_paths, changed_line_map)
                processed += 1
            except Exception as e:
                logging.error('Error processing report %s: %s', p, e)
    if not found:
        logging.info('No checkstyle artifacts found among candidates: %s', candidates)
    else:
        logging.info('AI suggester processed %d report(s).', processed)