## ADDED Requirements

### Requirement: PWA Application Shell
The system SHALL provide a progressive web application that can be installed on mobile devices.

#### Scenario: User adds app to home screen
- **WHEN** user visits the application in a supported browser (Chrome, Safari)
- **THEN** the browser SHALL display an "Add to Home Screen" prompt or option
- **AND** after installation, the app SHALL appear as a standalone icon on the device home screen

#### Scenario: App launches in standalone mode
- **WHEN** user taps the installed app icon
- **THEN** the app SHALL launch in standalone mode (without browser chrome)
- **AND** the display property in manifest.json SHALL be set to "standalone"

### Requirement: Manifest Configuration
The system SHALL provide a valid web app manifest file with required fields.

#### Scenario: Manifest contains multilingual names
- **WHEN** the manifest.json file is loaded
- **THEN** it SHALL contain a "name" field with translations in German, English, and Chinese
- **AND** it SHALL contain a "short_name" field
- **AND** the "lang" field SHALL be set to the default language (de)

#### Scenario: Manifest contains icon definitions
- **WHEN** the manifest.json file is loaded
- **THEN** it SHALL define icons in at least 192x192 and 512x512 sizes
- **AND** icon paths SHALL reference files in the public/icons/ directory

### Requirement: Base Layout Structure
The system SHALL provide a consistent layout structure with navigation elements.

#### Scenario: App displays top navigation bar
- **WHEN** the application is loaded
- **THEN** a top navigation bar SHALL be displayed
- **AND** the navigation bar SHALL contain the app title "Sushi Aachen"
- **AND** a language switcher placeholder SHALL be present in the navigation bar

#### Scenario: App displays bottom tab bar
- **WHEN** the application is loaded
- **THEN** a bottom tab bar SHALL be displayed on mobile viewports
- **AND** the tab bar SHALL contain tabs for "首页" (Home), "菜单" (Menu), "我的" (Profile)

### Requirement: Responsive Design
The system SHALL adapt layout for different screen sizes.

#### Scenario: Layout adapts to mobile viewport
- **WHEN** the viewport width is less than 768px
- **THEN** the bottom tab bar SHALL be visible
- **AND** the layout SHALL use mobile-friendly spacing and touch targets (minimum 44px)

#### Scenario: Layout adapts to desktop viewport
- **WHEN** the viewport width is 768px or greater
- **THEN** the layout MAY hide the bottom tab bar
- **AND** the layout SHALL maintain readability and proper spacing
