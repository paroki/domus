Feature: Diocese and Parish tenant onboarding, keuskupan-admin workflow, and 4-scope /users directory

  @super-admin
  Scenario: Super Admin onboards Diocese tenant, appoints keuskupan-admin, who onboards Parish tenant and appoints paroki-admin
    When I create a keuskupan with code "e2e-k-ten" and name "Keuskupan Tenant E2E"
    And I create a kevikepan under keuskupan "Keuskupan Tenant E2E" with code "e2e-kv-ten" and name "Kevikepan Tenant E2E"
    And I create a paroki under keuskupan "Keuskupan Tenant E2E" with code "e2e-p-awal" and name "Paroki Awal E2E"
    When I open "/tenant/new"
    And I onboard a "keuskupan" tenant for "Keuskupan Tenant E2E (e2e-k-ten)" with timezone "Asia/Jakarta"
    Then I see the tenant detail page for "Keuskupan Tenant E2E"
    Given a global user with email "keuskupanadmin.e2e@domus.test" name "Admin Keuskupan E2E" phone "+6281234567101" exists
    And a global user with email "parokiadmin2.e2e@domus.test" name "Admin Paroki Dua E2E" phone "+6281234567102" exists
    When I open "/users"
    Then I see the users directory page
    And I see users filter buttons "Pengguna Global, Admin & Anggota Keuskupan, Admin & Anggota Paroki"
    When I search users for "keuskupanadmin.e2e@domus.test"
    And I open user detail "keuskupanadmin.e2e@domus.test"
    And I switch user detail tab to "Keuskupan"
    And I add user to keuskupan "Keuskupan Tenant E2E" with role "Admin Keuskupan"
    Then I see user keuskupan membership "Keuskupan Tenant E2E" with role "Admin Keuskupan"
    When I sign in as keuskupan admin "keuskupanadmin.e2e@domus.test" named "Admin Keuskupan E2E" for keuskupan "e2e-k-ten"
    And I open "/tenant/profile"
    Then I see the paroki profile page
    When I update the paroki profile with:
      | timezone | Asia/Makassar                 |
      | kopSurat | Keuskupan Tenant E2E Official |
    Then I see the profile saved banner
    When I open "/tenant/profile"
    Then I see the paroki profile fields match:
      | timezone | Asia/Makassar                 |
      | kopSurat | Keuskupan Tenant E2E Official |
    When I create a paroki under keuskupan "Keuskupan Tenant E2E" with code "e2e-p-ka" and name "Paroki Keuskupan E2E"
    And I open "/tenant/new"
    And I onboard a "paroki" tenant for "Paroki Keuskupan E2E (e2e-p-ka)" with timezone "Asia/Makassar"
    Then I see the tenant detail page for "Paroki Keuskupan E2E"
    When I open "/users"
    Then I see the users directory page
    And I see users filter buttons "Admin & Anggota Keuskupan, Admin & Anggota Paroki"
    When I click users filter button "Admin & Anggota Keuskupan"
    And I open user detail "Admin Keuskupan E2E"
    And I switch user detail tab to "Paroki"
    And I add user to paroki "Paroki Keuskupan E2E" with role "Admin Paroki"
    Then I see user paroki membership "Paroki Keuskupan E2E" with role "Admin Paroki"
