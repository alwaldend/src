# Android theme

## Purpose

Apply the shared Alwaldend visual identity in Jetpack Compose clients.

## Requirements

### Requirement: Shared Material theme

Android clients SHALL be able to apply shared light and dark roles, corner sizes and navigation weight through a Compose theme.

#### Scenario: System appearance changes

- **WHEN** an app using the theme switches to dark mode
- **THEN** the app uses the dark canvas, ink, controls and surfaces from the shared identity without network access
