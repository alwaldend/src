## REMOVED Requirements

### Requirement: Deferred offer search

**Reason**: Repeating a search during apply can invalidate the reviewed offer.

**Migration**: Pass the plan-time ID to the instance resource and ignore changes to that ID on an existing contract.

## ADDED Requirements

### Requirement: Plan-time offer selection

The module SHALL expose the first eligible offer ID during planning. By default an empty search SHALL fail. Callers handling existing contracts MAY opt into a null ID for an empty search.

#### Scenario: Retained rental without spare capacity

- **WHEN** a caller opts into empty results and no offers are available
- **THEN** the module returns a null ID, allowing the instance to retain its existing offer
