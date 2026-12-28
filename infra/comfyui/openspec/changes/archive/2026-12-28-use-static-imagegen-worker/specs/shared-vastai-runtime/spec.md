## MODIFIED Requirements

### Requirement: Adopt shared Vast.ai rental and model installation

Image generation SHALL preserve existing state ownership and use one worker release for personal and evaluation rentals.

#### Scenario: Use the shared implementation

- **WHEN** a caller uses the shared setup
- **THEN** The component and offline evaluator select the same image and startup contract without shipping application sources in rental requests.
