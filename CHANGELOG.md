# Changelog

## 0.2.2 - 2026. 12. 17.

### Fixed

- Docker image cross-compilation does not compile to the correct platform

## 0.2.1 - 2026. 12. 11.

### Fixed

- Some platforms may be get stuck when building the Docker image from a different architecture
- Incorrect books shown range when there are no books

## 0.2.0 - 2026. 12. 11.

### Breaking changes

- Books now can only be deleted if its not added to a collection by any user

### Added

- Shelfs
  - Users can add a book to their shelfs:
    - Want to Read
    - Currently Reading
    - Backlogged
    - Completed
  - Each book can only be at one shelf at a time
  - Books added by the user can be listed and filtered in a separate page
- Collections
  - Users can create collections to organize their books
  - One user can have as many collections as they want
  - One book can be only added to a collection once, but can be in multiple collections in the same time
  - Currently collections are only visible to the creator of the collection
- Ability to drag'n'drop files from any source, not just from local filesystem
- Ability to update book covers
- Titles for browser tabs
- SHELFD_SESSION_SECURE configuration option (see fixed section)

### Changed

- Color palette of the website, so it aligns more with the theme of a book library

### Fixed

- Authentication was only possible on encrypted connections. A new configuration option was added to disable the issuing of secure cookies (see .env.example)
- Files that were drag'n'dropped were not uploaded
- Book description filed not flagged as optional on the UI
- When the instance has 0 books, the books page shows the range of 1-0
- Sidebar not responsive on mobile devices
- Other responsivity issues
- [Internal] Invalid routes after a trailing slash still registered as a valid route
- [Internal] 404 routes rerouted the user to an empty Svelte SPA page

## [0.1.0] - 2026. 11. 10.

### Added

- User authentication, with multi user support per instance
- Book creation, update and deletion

[0.1.0]: https://github.com/Gilbike/shelfd/commits/v0.1.0
