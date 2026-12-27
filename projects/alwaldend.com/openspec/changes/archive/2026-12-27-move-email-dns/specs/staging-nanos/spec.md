## MODIFIED Requirements

### Requirement: Website DNS ownership

The website SHALL own the public apex routing and `www` records and both views of
`www-staging`. DC1 clients SHALL follow public production records. The local
staging record SHALL use the website's dedicated RouterOS login. The email
project SHALL own mail and mail-related verification records.

#### Scenario: Retire the Pages hostname

- **WHEN** the website reconciles after the Pages address pair is removed
- **THEN** production and staging answers remain unchanged and no Pages addresses are recreated
