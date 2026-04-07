# What
This request for discussion is a design document for Khang V. Tran's technical challenge
# Why
As a candidate for the position of Full Stack Software Engineer, one must fulfill the challenge of building a file system that satisfies a set of functional and on functional requirements.
This document serves as a design doc

### Functional Requirements
- Users should be able to log in and get authenticated with an API
- Users should be able to log out
- Users should be able to see the directory and contents (file names, types)
- users should be able to click on a sub dir and see the refreshed contents.
- Users should be able to filter the contents by file name (substring match). This is done by the client side
- Users should be able to sort the contents based on file name, type, size
- Users should have the clickable breadcrumbs
- The application should be stateful. The state should be encoded in the URL and not lost upon refresh
- The application should display errors and loadings appropriately

###  Non functional requirements
- High Security Posture
    - Authentication
    - **TLS Setup.**  avoid plain-text connections**.**
    - Protect against common web security vuln
- The contents should be readable


# Details

## UX

### User stories
The user accesses the application through web browsers at localhost:3000 and lands in the login page

![landingpage.jpg](landingpage.jpg)

After logging in, the user lands at the root directory of the file system. In this project, the root directory is the root of the repo
![root.jpg](root.jpg)

When the user clicks a directory:
- The application updates the URL to include the new path
- The frontend fetches directory contents from the backend
- The UI renders the new directory contents
- The breadcrumb is updated to reflect the current path

The user can filter files by entering a substring (e.g., "file") and sort by attributes (name, type, or size) by clicking the corresponding column headers.
When a sort option is selected:
- The sorting order toggles between ascending and descending
- The displayed file list updates accordingly
- The application updates the URL to reflect the current state. Example:
```text
http://localhost:3000/files/web/src/components?filter=file&sort=name&order=asc
```

On page reload:
- The application parses the URL parameters
- Restores the path, filter, and sorting state
- Renders the file list accordingly

![filterAndSort.jpg](filterAndSort.jpg)

The user clicks on the `Sign Out` button, the application opens the sign in page again

![loggedOut.drawio.jpg](loggedOut.drawio.jpg)

In addition, the user can also directly navigate using URL without having to authenticate first. In such case, the user will be prompted to log in
After logging in, the user will land at the directory path together with the state that they request originally.

### URL Navigation and Statefulness
The user can navigate through the file system using the browser URL:
- the user clicks around in the UI, and the URL updates
- the user refreshes the page, and the same state comes back
- the user uses the browser back/forward buttons
- the user pastes a URL into a new tab and lands on the same view
- the user can manually edit the URL and the app attempts to navigate to that state

The application is stateful and no state is lost upon refresh

URL Structure:
- Protocol: https. enforced through TLS
- Base URL: localhost
- Port: 3000 (for react web page) or 8080 (callAPI server directly)
- Route prefix: `/files`
  - Directory path: any directory segments after `/files`
- Queries:
  - filter: string
  - sort: string, one of `name` | `type` | `size`
  - order: string, one of `asc` | `desc`

Format
```text
https://localhost:3000/files/<directory-path>?filter=<filter-string>&sort=<sort-string>&order=<sort-order-string>
```
Example:
```text
https://localhost:3000/files/web/src/test?filter=file&sort=name&order=desc
```

## Special character and URL Encoding
One potential problem that we need to handle is the use of special characters (e.g, "?", "&", "="), which can appear in path or filter.
These character, when being written into the URL can break it. 
Therefore, we need to encode them before writing into the URL, and vice versa, decode them when reading from there.
The tool we can use are encodeURIComponent for path and URLSearchParams for query params.
Example:
```typescript
const directoryPath = "/web/My Files 1";
const filter = "foo & =";
const sort = "name";
const order = "asc";
```
the final encoded URL string should look like
```text
/files/web/My%20Files%201?filter=foo+%26+%3D&sort=name&order=asc
```
And after that, we set the encoded url to the browser (read more: useNavigate)

Previously, we have discussed the URL being stateful.
Now, regarding url encoding/decoding, the concern is users often entering regular non encoded texts. For these, the browser should by default encode them.
However, the application must decode it properly to process the logic

## API
#### **Path: /api/login**
http method: POST

This API expects username and password string. Upon receiving the request, the backend retrieves the stored hashed password and compares it with the provided password using bcrypt, check it against the map between username and hashed password in memory.
If the hashed password matches, the API will create a session cookie and send it back using `SetCookie`. Browser will stores the cookie and sends it automatically in subsequent requests.
```go
type LoginRequest struct {
	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"`
}
```

response schema:
```go
type LoginResponse struct {
    Username string `json:"username,omitempty"`
    Message  string `json:"message,omitempty"`
}
```

- 200 OK: success response code
- 400 Bad Request: missing username or password? Invalid request body
- 401 Unauthorized: Invalid username or password

---
#### **Path: /api/session**
httmp method: GET
the backend receuve the session token, and check the sessionid whether it can be found in memory
It then check for session expiry.
Finally, it respond to inform that the session is valid
- 200: OK. Session is still valid
- 401: Unauthorized. Missing or invalid cookie/ Session ID not found/ session expired

---
#### **Path: /api/logout**
http method: POST

The backend reads the session cookie, and finds the corresponding session in memory and deletes that session.
It executes SetCookie to clear out the cookie in the browser

- 204 No Content: logout successful
- 401: Unauthorized. invalid/expired cookie

---
#### **Path: /api/files/<directory-path>**
http method: GET 

This API accepts a request authenticated via session cookie.
Upon receiving the request, the backend reads the session id from the the request and look up the session in its memory (hash map)
If the session exists and has not expired, this api service will proceed with retrieving the content of the requested directory and return them in an array.
If the session is expired, it is deleted and the request returns 401 Unauthorized

Format:
```text
https://localhost:8080/api/files/<directory-path>
```

Example:
```text
https://localhost:8080/api/files/web/src/test
```

response schema:
```go
type EntryType string

const (
	EntryTypeFile EntryType = "file"
	EntryTypeDir  EntryType = "dir"
)

type DirectoryEntry struct {
	Name string    `json:"name"`
	Type EntryType `json:"type"`
	Size int64     `json:"size"`
}

type DirectoryResponse struct {
	Name     string           `json:"name"`
	Type     EntryType        `json:"type"`
	Size     int64            `json:"size"`
	Contents []DirectoryEntry `json:"contents"`
}

```
- 200 OK: directory returned successfully
- 400 Bad Request: malformed path parameter
- 401 Unauthorized: invalid/expired cookie
- 404 Not Found: requested path is invalid


## Security
- **TLS Version**: The backend API sets up and enforces TLS.  HTTP is not served; clients must use HTTPS explicitly.
 Currently, there are two version: 1.2 and 1.3 that Go will negotiate with the browser.
 For a quick comparison between the two version, the latter has lower latency, more modern cipher, more encryption for handshake.
 In this project, the minimum TLS version that we will go for is 1.3. Clients that do not support TLS 1.3 will fail to connect.
- **Directory Scope Control (Preventing Path Traversal)**:
To prevent the user to request for a path in the file system that is off the project directory. These measures will be implemented:
  - Defining the baseDir (the root dir of the project)
  - Normalize the path provided by the users
  - Build the full path (baseDir + normalized path)
  - Resolve the full Path
  - Check whether the path leads out the base dir. Reject it if it is.
- **Password hashing**: the implementation will use bcrypt, which is based on Blowfish algorithm
- **Authentication**: the approach is to use Session Cookies
  - First, for this project, we set up a number of dummy users with hardcoded credentials (usernames/passwords). The password will be hashed and saved into memory.
  - When a users log in with their credentials, If the username/ hashed password match the stored credentials in the backend memory, we prepare a cookie to send back to the client. The cookie includes these attributes:
    - Cookie Name: a string (e.g, session_id) that represents the cookie.
    - Value: a randomly generated session ID (using UUID), which is unguessable. We are going to use the "github.com/google/uuid" library to generate one.
    - MaxAge: cookie time to live (TTL) for the browser side
    - HttpOnly: set to true, to ensure that JavaScript script can not read it with document.cookie
    - Secure: configure cookie only sent over https
    - SameSite: to mitigate CSRF risk.
  - Notice: in addition to the MaxAge, which is for the browser to keep track of the cookie's TTL, we also set up a time of expiration for the backend server. 
    As a step of the authentication, the backend will check if the session is still valid. 
    Without this logic, the backend will have less control and will have to rely on the browser for expiration check, as a result expired sessions will pile up in memory. 

- **CSRF**: this is a security vulnerability where the malicious actor manipulates the victim browser into making state changing action on a website where the victim has already been authenticated. 
  - The attack vector is to exploit automatic browser authorization (e.g, with cookies). 
  - The mitigation: In this design, The cookie is configured with `SameSite=Lax`, which prevents most cross site POST/PUT/DELETE requests from including cookies.

- **XSS**: this is a threat where a malicious actor injects JavaScript into the application, which executes in the victim's browser. 
  - The mitigation: the session cookie is configured with `HttpOnly`, which prevents JavaScript from accessing it via `document.cookie`. 
  - This significantly reduces the risk of session token theft compared to storing tokens in localStorage

- **Session Hijacking/Token phishing prevention**: the exploit where the malicious actors obtain a user's valid information and use it to impersonate said user. 
  - The mitigation: in this design, with cookie is configured as `Secure`, the communication is transmitted over https. 
  - Also, The session cookie is configured to be HttpOnly, preventing JavaScript to access it. 
  - In addition, The session and cookie themselves have expiration time, which limit the damage if they are compromised.
  
    
## Privacy
Assuming that privacy here means the data privacy for user, it is not applicable for the scope of this project


## Proto Specification
Not applicable for the scope of this project


## Scale
Not applicable for the scope of this project
 
## Backward Compatibility
Not applicable for the scope of this project

## Audit Events
Not applicable for the scope of this project

## Observability
Not applicable for the scope of this project

## Product Usage
Not applicable for the scope of this project

## Test Plan
The candidate will create a few unit test for scenarios that make sense to this project. the granularity of these tests is to be determined from the discussion of the candidate and the interviewer team.
The test plan will also assess the error handling for negative cases. The cases include but not limited to:
- url navigation with the wrong API endpoint.
- url navigation with non-existing directory path.
- the request contains invalid query param (e.g, the query contains sorting direction asc/desc but no sorting field).


