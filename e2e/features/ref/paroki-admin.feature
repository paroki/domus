Feature: Paroki Admin settings, profile, wilayah, and lookups

  @paroki-admin
  Scenario: Paroki Admin sees paroki settings tiles and is denied super-admin paroki route
    When I open "/settings"
    Then I see the settings page
    And I see settings tiles "Kamus Referensi"
    And I do not see settings tiles "Struktur Gerejawi, Wilayah Sipil, Administrasi Paroki, Sistem & Integrasi"
    When I open "/settings/gerejawi/paroki"
    Then I see the super admin restriction banner on paroki page

  @paroki-admin
  Scenario: Paroki Admin updates tenant operational profile and changes persist across reload
    When I open "/tenant/profile"
    Then I see the paroki profile page
    When I update the paroki profile with:
      | timezone | Asia/Jakarta                              |
      | logoUrl  | https://e2e.paroki.org/logo.png           |
      | kopSurat | Paroki St. Yohanes Rasul - Jakarta Pusat  |
    Then I see the profile saved banner
    When I open "/tenant/profile"
    Then I see the paroki profile fields match:
      | timezone | Asia/Jakarta                              |
      | logoUrl  | https://e2e.paroki.org/logo.png           |
      | kopSurat | Paroki St. Yohanes Rasul - Jakarta Pusat  |

  @paroki-admin
  Scenario: Paroki Admin manages wilayah and lingkungan with TENANT_IN_USE delete guard
    When I open "/tenant/wilayah"
    Then I see the wilayah page
    When I create a wilayah named "Wilayah Auto E2E" expecting auto code "wilayah-auto-e2e"
    Then I see wilayah "Wilayah Auto E2E" with code "wilayah-auto-e2e"
    When I filter wilayah by status "false"
    Then I do not see wilayah "Wilayah Auto E2E"
    When I filter wilayah by status "true"
    And I create a lingkungan under wilayah "Wilayah Auto E2E" named "Lingkungan Auto E2E" expecting auto code "lingkungan-auto-e2e"
    Then I see lingkungan "Lingkungan Auto E2E" with code "lingkungan-auto-e2e"
    When I filter lingkungan by status "false"
    Then I do not see lingkungan "Lingkungan Auto E2E"
    When I filter lingkungan by status "true"
    And I delete wilayah "Wilayah Auto E2E"
    Then I see wilayah error "Data masih digunakan oleh data lain dan tidak dapat dihapus."
    When I delete lingkungan "Lingkungan Auto E2E"
    Then I do not see lingkungan "Lingkungan Auto E2E"
    When I delete wilayah "Wilayah Auto E2E"
    Then I do not see wilayah "Wilayah Auto E2E"

  @paroki-admin
  Scenario: Paroki Admin views read-only global lookups and manages paroki-scoped lookups
    When I open "/settings/lookups"
    Then I do not see lookup category "Agama" on settings lookups
    And I do not see lookup category "Golongan Darah" on settings lookups
    Given a global lookup exists in category "status_paroki" with code "global-ro-e2e" and label "Status Global E2E"
    When I open "/settings/lookups?category=status_paroki"
    Then I see the lookups page
    And I see lookup "Status Global E2E" with scope "Global"
    And lookup "Status Global E2E" is read-only
    When I create a paroki lookup in category "org_position" with code "sekretaris-e2e" and label "Sekretaris E2E"
    Then I see lookup "Sekretaris E2E" with scope "Paroki"
    When I edit lookup "Sekretaris E2E" to label "Sekretaris E2E Updated"
    Then I see lookup "Sekretaris E2E Updated" with scope "Paroki"
    When I toggle active state for lookup "Sekretaris E2E Updated"
    And I filter lookups by status "true"
    Then I do not see lookup "Sekretaris E2E Updated"
    When I filter lookups by status "false"
    Then I see lookup "Sekretaris E2E Updated" with scope "Paroki"
    When I delete lookup "Sekretaris E2E Updated"
    Then I do not see lookup "Sekretaris E2E Updated"
