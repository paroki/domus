Feature: Super Admin paroki settings, keuskupan, paroki, and global lookups

  @super-admin
  Scenario: Super Admin sees only global settings tiles and is restricted from paroki-admin routes
    When I open "/settings"
    Then I see the settings page
    And I see settings tiles "Struktur Gerejawi, Wilayah Sipil, Kamus Referensi, Sistem & Integrasi"
    And I do not see settings tiles "Administrasi Paroki"
    When I open "/settings/gerejawi/paroki"
    And I create a keuskupan with code "9101" and name "Keuskupan E2E 1"
    And I create a paroki under keuskupan "Keuskupan E2E 1" with code "9201" and name "Paroki E2E 1"

  @authenticated
  Scenario: Regular user is denied access to keuskupan and paroki management
    When I open "/settings/gerejawi/paroki"
    Then I see the super admin restriction banner on paroki page

  @super-admin
  Scenario: Super Admin manages keuskupan and paroki tenant lifecycle
    When I open "/settings/gerejawi/paroki"
    Then I see the paroki page
    When I create a keuskupan with code "9102", name "Keuskupan Hapus E2E", telepon "+62215550101", and email "sekretariat@keuskupan-e2e.org"
    Then I see keuskupan "Keuskupan Hapus E2E" with code "9102"
    When I filter keuskupan by status "false"
    Then I do not see keuskupan "Keuskupan Hapus E2E"
    When I filter keuskupan by status "true"
    And I create a paroki under keuskupan "Keuskupan Hapus E2E" with code "9202" and name "Paroki Hapus E2E"
    Then I see the paroki users directory shortcut
    And I see paroki "Paroki Hapus E2E" with code "9202"
    When I delete paroki "Paroki Hapus E2E"
    Then I do not see paroki "Paroki Hapus E2E"
    When I delete keuskupan "Keuskupan Hapus E2E"
    Then I do not see keuskupan "Keuskupan Hapus E2E"

  @super-admin
  Scenario: Super Admin performs global reference lookups CRUD
    When I open "/settings/lookups"
    Then I see the lookups page
    When I create a global lookup in category "status_paroki" with code "e2e-mandiri" and label "Mandiri E2E"
    Then I see lookup "Mandiri E2E" with scope "Global"
    When I edit lookup "Mandiri E2E" to label "Mandiri E2E Updated"
    Then I see lookup "Mandiri E2E Updated" with scope "Global"
    When I toggle active state for lookup "Mandiri E2E Updated"
    And I filter lookups by status "true"
    Then I do not see lookup "Mandiri E2E Updated"
    When I filter lookups by status "false"
    Then I see lookup "Mandiri E2E Updated" with scope "Global"
    When I delete lookup "Mandiri E2E Updated"
    Then I do not see lookup "Mandiri E2E Updated"

  @super-admin
  Scenario: Super Admin manages kevikepan, sipil hierarchy with REF_IN_USE, and paroki wizard
    When I create a keuskupan with code "9103" and name "Keuskupan Wizard E2E"
    And I create a kevikepan under keuskupan "Keuskupan Wizard E2E" with code "9301" and name "Kevikepan Pusat E2E"
    Then I see kevikepan "Kevikepan Pusat E2E" with code "9301"
    When I create a kota with code "3171" and name "Kota Jakarta Pusat E2E"
    And I create a kecamatan under kota "Kota Jakarta Pusat E2E" with code "317101" and name "Gambir E2E"
    And I create a kelurahan under kecamatan "Gambir E2E" with code "31710101" name "Gambir Kel E2E" and kodePos "10110"
    When I delete kota "Kota Jakarta Pusat E2E"
    Then I see ref error "Data masih digunakan oleh data lain dan tidak dapat dihapus."
    When I delete kelurahan "Gambir Kel E2E"
    Then I do not see kelurahan "Gambir Kel E2E"
    When I delete kecamatan "Gambir E2E"
    Then I do not see kecamatan "Gambir E2E"
    When I delete kota "Kota Jakarta Pusat E2E"
    Then I do not see kota "Kota Jakarta Pusat E2E"
    When I create a paroki under keuskupan "Keuskupan Wizard E2E" with code "9203" and name "Paroki Wizard E2E"
    And I edit paroki struktur kodeResmi to "KAJ-WIZ-01"
    Then I see paroki "Paroki Wizard E2E" with code "9203"
    When I delete paroki "Paroki Wizard E2E"
    Then I do not see paroki "Paroki Wizard E2E"
    When I delete kevikepan "Kevikepan Pusat E2E"
    Then I do not see kevikepan "Kevikepan Pusat E2E"
    When I delete keuskupan "Keuskupan Wizard E2E"
    Then I do not see keuskupan "Keuskupan Wizard E2E"
