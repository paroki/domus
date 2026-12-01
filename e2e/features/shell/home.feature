Feature: Home page smoke

  Scenario: Anonymous visitor is redirected to login
    When I open "/"
    Then I am on "/login"
    And I see the login page

  @super-admin
  Scenario: Super Admin sees home page and launcher menus
    When I open "/"
    Then I am on "/"
    And I see the home page with admin launcher menus

  @org-member
  Scenario: Member sees Event Feeds, responds to liturgical duty and event RSVP, and switches to Menu tab
    Given the parish has a parish-level event "Kegiatan Home Feed E2E" with RSVP enabled
    And I am assigned as "lektor" on Mass schedule "Misa Tugas Home E2E"
    When I open "/"
    Then I am on "/"
    And I see liturgical duty "Misa Tugas Home E2E" in Event Feeds
    When I confirm liturgical duty "Misa Tugas Home E2E" in Event Feeds
    Then I see liturgical duty "Misa Tugas Home E2E" status "Siap bertugas" in Event Feeds
    And I see upcoming event "Kegiatan Home Feed E2E" in Event Feeds
    When I RSVP "Hadir" on upcoming event "Kegiatan Home Feed E2E" in Event Feeds
    Then I see RSVP "Hadir" selected on upcoming event "Kegiatan Home Feed E2E" in Event Feeds
    When I open the home Menu tab
    Then I see launcher tiles "Organisasi, Kegiatan"
