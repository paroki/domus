Feature: Klerus Directory, Registration, and Paroki Assignments

  @paroki-admin
  Scenario: Parish Admin registers clergy, auto-rotates Pastor Kepala with ref.paroki.pastor sync, assigns parallel Pastor Rekan, and views parish directory
    When I open "/"
    Then I see launcher tiles "Klerus"
    When I open "/klerus"
    Then I see the Klerus directory with active parish scope
    When I sign in as super admin on the active paroki
    And I open "/klerus/new"
    And I register klerus "Yohanes Pertama E2E" as "imam" "diosesan" with initial paroki assignment "pastor_kepala" starting "2026-01-01"
    Then I see klerus detail titled "RD. Yohanes Pertama E2E, Pr"
    And I see penugasan "Pastor Kepala Paroki" with badge "Aktif"
    And the active paroki pastor display name is "RD. Yohanes Pertama E2E, Pr"
    When I open "/klerus/new"
    And I register klerus "Petrus Kedua E2E" as "imam" "diosesan" with initial paroki assignment "pastor_kepala" starting "2026-06-01"
    Then I see klerus detail titled "RD. Petrus Kedua E2E, Pr"
    And I see penugasan "Pastor Kepala Paroki" with badge "Aktif"
    And the active paroki pastor display name is "RD. Petrus Kedua E2E, Pr"
    When I open klerus detail for "Yohanes Pertama E2E"
    Then I see penugasan "Pastor Kepala Paroki" with badge "Riwayat"
    When I add paroki assignment "pastor_rekan" starting "2026-06-02" on the open klerus
    Then I see penugasan "Pastor Rekan" with badge "Aktif"
    And the active paroki pastor display name is "RD. Petrus Kedua E2E, Pr"
    When I open "/klerus"
    Then I see klerus "RD. Petrus Kedua E2E, Pr" in the parish directory
    And I see klerus "RD. Yohanes Pertama E2E, Pr" in the parish directory
