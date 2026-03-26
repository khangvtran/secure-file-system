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
- The application should be stateful. The state should be encoded in the URL and not less upon refresh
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
The user accesses the application through web browsers at localhost:3000 and lands in the log in page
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
- The application updates the URL to reflect the current state:
```azure
/?path=/current/path&filter=file&sort=name&order=asc
```

On page reload:
- The application parses the URL parameters
- Restores the path, filter, and sorting state
- Renders the file list accordingly

![filterAndSort.jpg](filterAndSort.jpg)

The user clicks on the `Sign Out` button, the application opens the sign in page again
![loggedOut.drawio.jpg](loggedOut.drawio.jpg)

In addition, the user can also directly navigate using URL without authentication. In such case, the user will be prompted to log in
After logging in, the user will land at the directory path together with the state that they request originally.

### URL Navigation and Statefulness
The user can navigate through the file system using the browser URL.
The application is stateful and no state is loss upon refresh

URL Structure
- Protocol: https. enforced through TLS
- Base URL: localhost
- Port: 3000 (for react web page) or 8080 (callAPI server directly)
- API end point: /api/\<service\>
- Queries:
  - path: string
  - filer: string
  - sort: string, one of `name`, `type`, `size`
  - order: string, one of `asc`, `desc`

Example:
```go
https://localhost:8080/api/filesystem?path=/web/src/test?filter=file&sort=name&order=desc
```

## API
#### **Path: /api/login**

This API expects username and password string. Upon receiving the request, it will hash the password, check it against the database.
If the hashsed password matches, the API will generate a token and associate that token to the username and save it into memory. This Token will be returned to the api callers.
```go
type LoginRequest struct {
    Username string `json:"username,omitempty"`
	Password string `json: "password, omitempty"`
}
```

response schema:
```go
type LoginResponse struct {
    Token    string `json:"token,omitempty"`
    Username string `json:"username,omitempty"`
}
```

---
#### **Path: /api/logout**

bearer: contains token
This API will delete the token in memory and affectively end the session for this user.
All subsequents api calls will require creating new session, which means the user will have to log in again.

---
#### **Path: /api/filesystem**

This API accept the request that carry a token, which will be check against a user in memory.
If the user exists, it will get the files in the current directory and send it back to the callers.

bearer: contains token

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

## Security
- TLS: The backend API sets up and enforces TLS. Ifa request comes in without unsecured (i.e, http instead of https), it will fail
- Authentication: the tentative direction is session/token. For this project, we hard code the usernames and password for a number of users. 
he password itself will be hashed and saved into a database. When a users log in with their credentials (username/password).
If the username/password are good, the backend api generate a token, associate it with the username and save it in memory.
In the subsequent request, the react front end and curl request will assign that token into the bearer and the api will check for it.
Upon logging out, this username/token will be deleted in memory.

## Privacy
Assuming that privacy here means the data privacy for user, it is ot applicable for the scope of this project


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
The candidate will create a few unit test for scenarios that make sense. the granularity of these tests is to be determined from the discussion of the candidate and the interviewer team.
The test plan will also assess the error handling for negative cases. The cases include but not limit to:
- url navigation with the wrong API endpoint.
- url navigation with non-existing directory path.
- the request contains invalid query param (e.g, the query contains sorting direction asc/desc but no sorting field).
- Internal Server Error



