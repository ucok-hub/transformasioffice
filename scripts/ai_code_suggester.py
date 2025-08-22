import os
import requests
import xml.etree.ElementTree as ET

def get_code_snippet(file_path, line_number, context_lines=5):
    """Extracts a code snippet from a file."""
    with open(file_path, 'r') as f:
        lines = f.readlines()
    
    start = max(0, line_number - context_lines)
    end = min(len(lines), line_number + context_lines)
    
    snippet = ""
    for i in range(start, end):
        snippet += f"{i+1}: {lines[i]}"
    return snippet

def get_openai_suggestion(code_snippet, message):
    """Gets a code suggestion from the OpenAI API."""
    headers = {
        "Authorization": f"Bearer {os.environ['OPENAI_API_KEY']}",
        "Content-Type": "application/json"
    }
    
    prompt = f"""
    The following code has an issue:
    
    ```
    {code_snippet}
    ```
    
    The error message is: "{message}"
    
    Please provide a code suggestion to fix this issue.
    """
    
    data = {
        "model": "gpt-3.5-turbo",
        "messages": [
            {"role": "system", "content": "You are a helpful assistant that provides code suggestions."}, 
            {"role": "user", "content": prompt}
        ]
    }
    
    response = requests.post("https://api.openai.com/v1/chat/completions", headers=headers, json=data)
    response.raise_for_status()
    
    return response.json()["choices"][0]["message"]["content"].strip()

def post_gitlab_comment(project_id, merge_request_iid, filename, line, suggestion):
    """Posts a comment to a GitLab merge request."""
    headers = {"PRIVATE-TOKEN": os.environ['GITLAB_TOKEN']}
    
    # Create a new discussion
    discussion_url = f"https://gitlab.com/api/v4/projects/{project_id}/merge_requests/{merge_request_iid}/discussions"
    
    position = {
        "position_type": "text",
        "base_sha": os.environ.get("CI_MERGE_REQUEST_DIFF_BASE_SHA"),
        "head_sha": os.environ.get("CI_COMMIT_SHA"),
        "new_path": filename,
        "new_line": line
    }
    
    data = {
        "body": f"**AI Code Suggestion:**\n\n````suggestion\n{suggestion}\n````",
        "position": position
    }
    
    response = requests.post(discussion_url, headers=headers, json=data)
    response.raise_for_status()


def process_checkstyle_report(report_path):
    """Processes a checkstyle report and posts suggestions."""
    tree = ET.parse(report_path)
    root = tree.getroot()
    
    for file_element in root.findall('file'):
        filename = file_element.get('name')
        for error in file_element.findall('error'):
            line = int(error.get('line'))
            message = error.get('message')
            
            try:
                code_snippet = get_code_snippet(filename, line)
                suggestion = get_openai_suggestion(code_snippet, message)
                post_gitlab_comment(os.environ['CI_PROJECT_ID'], os.environ['CI_MERGE_REQUEST_IID'], filename, line, suggestion)
            except Exception as e:
                print(f"Error processing {filename}:{line}: {e}")

if __name__ == "__main__":
    if os.path.exists("application/backend/golangci-lint-report.checkstyle"):
        process_checkstyle_report("application/backend/golangci-lint-report.checkstyle")
    if os.path.exists("application/frontend/eslint-report.checkstyle"):
        process_checkstyle_report("application/frontend/eslint-report.checkstyle")