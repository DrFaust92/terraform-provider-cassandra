package cassandra

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/gocql/gocql"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccCassandraGrant_keyspace(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCassandraGrantDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCassandraGrantConfig("grant_ks_role", `
    privilege     = "select"
    resource_type = "keyspace"
    keyspace_name = cassandra_keyspace.ks.name
`),
				Check: resource.ComposeTestCheckFunc(
					testAccCassandraGrantExists("cassandra_grant.grant"),
					resource.TestCheckResourceAttr("cassandra_grant.grant", "privilege", "select"),
					resource.TestCheckResourceAttr("cassandra_grant.grant", "resource_type", "keyspace"),
					resource.TestCheckResourceAttr("cassandra_grant.grant", "keyspace_name", "grant_test_ks"),
					resource.TestCheckResourceAttr("cassandra_grant.grant", "grantee", "grant_ks_role"),
				),
			},
		},
	})
}

func TestAccCassandraGrant_allKeyspaces(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCassandraGrantDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCassandraGrantConfig("grant_all_ks_role", `
    privilege     = "modify"
    resource_type = "all keyspaces"
`),
				Check: testAccCassandraGrantExists("cassandra_grant.grant"),
			},
		},
	})
}

func TestAccCassandraGrant_role(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCassandraGrantDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCassandraGrantConfig("grant_role_role", `
    privilege     = "alter"
    resource_type = "role"
    role_name     = cassandra_role.target.name
`) + fmt.Sprintf(`
resource "cassandra_role" "target" {
    name     = "grant_role_target"
    password = %q
}
`, testAccRolePassword),
				Check: resource.ComposeTestCheckFunc(
					testAccCassandraGrantExists("cassandra_grant.grant"),
					resource.TestCheckResourceAttr("cassandra_grant.grant", "role_name", "grant_role_target"),
				),
			},
		},
	})
}

// A grantee name with characters that html/template would escape must reach
// Cassandra unchanged.
func TestAccCassandraGrant_granteeSpecialCharacters(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCassandraGrantDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCassandraGrantConfig("app&ops<1>", `
    privilege     = "select"
    resource_type = "keyspace"
    keyspace_name = cassandra_keyspace.ks.name
`),
				Check: resource.ComposeTestCheckFunc(
					testAccCassandraGrantExists("cassandra_grant.grant"),
					resource.TestCheckResourceAttr("cassandra_grant.grant", "grantee", "app&ops<1>"),
				),
			},
		},
	})
}

// A grant revoked outside Terraform must be planned for re-creation, not fail
// the refresh.
func TestAccCassandraGrant_disappears(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCassandraGrantDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCassandraGrantConfig("grant_gone_role", `
    privilege     = "select"
    resource_type = "keyspace"
    keyspace_name = cassandra_keyspace.ks.name
`),
				Check: resource.ComposeTestCheckFunc(
					testAccCassandraGrantExists("cassandra_grant.grant"),
					testAccCassandraGrantRevoke("cassandra_grant.grant"),
				),
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

func TestAccCassandraGrant_mbean(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCassandraGrantDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCassandraGrantConfig("grant_mbean_role", `
    privilege     = "select"
    resource_type = "mbean"
    mbean_name    = "org.apache.cassandra.db:type=StorageService"
`),
				Check: testAccCassandraGrantExists("cassandra_grant.grant"),
			},
		},
	})
}

func TestAccCassandraGrant_mbeans(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCassandraGrantDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCassandraGrantConfig("grant_mbeans_role", `
    privilege     = "select"
    resource_type = "mbeans"
    mbean_pattern = "org.apache.cassandra.db:type=*"
`),
				Check: testAccCassandraGrantExists("cassandra_grant.grant"),
			},
		},
	})
}

// The test cluster enables user_defined_functions_enabled.
func TestAccCassandraGrant_function(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCassandraGrantDestroy,
		Steps: []resource.TestStep{
			{
				PreConfig: func() { testAccCreateFunction(t) },
				Config: testAccCassandraGrantConfig("grant_function_role", `
    privilege     = "execute"
    resource_type = "function"
    keyspace_name = "grant_test_udf"
    function_name = "plus_one(int)"
`),
				Check: testAccCassandraGrantExists("cassandra_grant.grant"),
			},
		},
	})
}

// testAccCreateFunction creates the grant_test_udf keyspace and its plus_one
// function; Terraform cannot manage functions.
func testAccCreateFunction(t *testing.T) {
	session, err := testAccCluster().CreateSession()
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	for _, q := range []string{
		`CREATE KEYSPACE IF NOT EXISTS grant_test_udf WITH REPLICATION = { 'class' : 'SimpleStrategy', 'replication_factor' : 1 }`,
		`CREATE OR REPLACE FUNCTION grant_test_udf.plus_one(i int) RETURNS NULL ON NULL INPUT RETURNS int LANGUAGE java AS 'return i + 1;'`,
	} {
		if err := session.Query(q).Exec(); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() {
		session, err := testAccCluster().CreateSession()
		if err != nil {
			t.Error(err)
			return
		}
		defer session.Close()
		if err := session.Query(`DROP KEYSPACE IF EXISTS grant_test_udf`).Exec(); err != nil {
			t.Error(err)
		}
	})
}

func TestAccCassandraGrant_invalidResourceForPrivilege(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccCassandraGrantConfig("grant_invalid_role", `
    privilege     = "select"
    resource_type = "all roles"
`),
				ExpectError: regexp.MustCompile("all roles resource not applicable for privilege select"),
			},
		},
	})
}

// testAccCassandraGrantConfig creates a keyspace and a role named grantee and
// a cassandra_grant.grant to that role with the given grant arguments.
func testAccCassandraGrantConfig(grantee, grantArgs string) string {
	return fmt.Sprintf(`
resource "cassandra_keyspace" "ks" {
    name                 = "grant_test_ks"
    replication_strategy = "SimpleStrategy"
    strategy_options     = {
      replication_factor = 1
    }
}

resource "cassandra_role" "grantee" {
    name     = %q
    password = %q
}

resource "cassandra_grant" "grant" {
    grantee = cassandra_role.grantee.name
%s
}
`, grantee, testAccRolePassword, grantArgs)
}

// testAccGrantFromState rebuilds the Grant from state attributes, mirroring parseData.
func testAccGrantFromState(rs *terraform.ResourceState) *Grant {
	a := rs.Primary.Attributes
	resourceType := a[identifierResourceType]
	grant := &Grant{
		Privilege:    a[identifierPrivilege],
		ResourceType: resourceType,
		Grantee:      a[identifierGrantee],
	}
	for _, r := range resourcesThatRequireKeyspaceQualifier {
		if r == resourceType {
			grant.Keyspace = a[identifierKeyspaceName]
		}
	}
	if key := resourceTypeToIdentifier[resourceType]; key != "" {
		grant.Identifier = a[key]
	}
	return grant
}

// testAccGrantRows runs LIST ... OF grantee and returns the number of rows.
func testAccGrantRows(session *gocql.Session, grant *Grant) (int, error) {
	query, err := grant.statement("LIST", "OF")
	if err != nil {
		return 0, err
	}
	iter := session.Query(query).Iter()
	rows := iter.NumRows()
	return rows, iter.Close()
}

func testAccCassandraGrantExists(resourceKey string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceKey]
		if !ok {
			return fmt.Errorf("not found: %s", resourceKey)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("no ID is set")
		}

		session, err := testAccCluster().CreateSession()
		if err != nil {
			return err
		}
		defer session.Close()

		grant := testAccGrantFromState(rs)
		rows, err := testAccGrantRows(session, grant)
		if err != nil {
			return err
		}
		if rows == 0 {
			return fmt.Errorf("grant %+v not found in Cassandra", grant)
		}
		return nil
	}
}

func testAccCassandraGrantRevoke(resourceKey string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceKey]
		if !ok {
			return fmt.Errorf("not found: %s", resourceKey)
		}

		session, err := testAccCluster().CreateSession()
		if err != nil {
			return err
		}
		defer session.Close()

		query, err := testAccGrantFromState(rs).statement("REVOKE", "FROM")
		if err != nil {
			return err
		}
		return session.Query(query).Exec()
	}
}

func testAccCassandraGrantDestroy(s *terraform.State) error {
	session, err := testAccCluster().CreateSession()
	if err != nil {
		return err
	}
	defer session.Close()

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "cassandra_grant" {
			continue
		}

		grant := testAccGrantFromState(rs)
		rows, err := testAccGrantRows(session, grant)
		if err != nil {
			// The grantee role is destroyed with the grant, and listing the
			// permissions of a role that no longer exists is an error.
			if strings.Contains(err.Error(), "doesn't exist") {
				continue
			}
			return err
		}
		if rows > 0 {
			return fmt.Errorf("grant %+v still exists", grant)
		}
	}
	return nil
}

func TestGrantStatement(t *testing.T) {
	tests := []struct {
		grant Grant
		want  string
	}{
		{Grant{Privilege: "select", ResourceType: resourceAllKeyspaces, Grantee: "app"}, `GRANT select ON all keyspaces TO "app"`},
		{Grant{Privilege: "select", ResourceType: resourceKeyspace, Keyspace: "ks", Grantee: `we"ird`}, `GRANT select ON keyspace "ks" TO "we""ird"`},
		{Grant{Privilege: "modify", ResourceType: resourceTable, Keyspace: "ks", Identifier: "t", Grantee: "app"}, `GRANT modify ON table "ks"."t" TO "app"`},
		{Grant{Privilege: "alter", ResourceType: resourceRole, Identifier: `r"x`, Grantee: "app"}, `GRANT alter ON role "r""x" TO "app"`},
		{Grant{Privilege: "select", ResourceType: resourceMbean, Identifier: "org.apache.cassandra.db:type=Tables", Grantee: "app"}, `GRANT select ON mbean 'org.apache.cassandra.db:type=Tables' TO "app"`},
		{Grant{Privilege: "select", ResourceType: resourceMbeans, Identifier: "a:type='x',*", Grantee: "app"}, `GRANT select ON mbeans 'a:type=''x'',*' TO "app"`},
		{Grant{Privilege: "execute", ResourceType: resourceFunction, Keyspace: "ks", Identifier: "fn(int, frozen<map<text, int>>)", Grantee: "app"}, `GRANT execute ON function "ks"."fn"(int, frozen<map<text, int>>) TO "app"`},
		{Grant{Privilege: "execute", ResourceType: resourceFunction, Keyspace: "ks", Identifier: "fn", Grantee: "app"}, `GRANT execute ON function "ks"."fn"() TO "app"`},
	}
	for _, tt := range tests {
		got, err := tt.grant.statement("GRANT", "TO")
		if err != nil {
			t.Errorf("%+v: %s", tt.grant, err)
			continue
		}
		if got != tt.want {
			t.Errorf("got  %s\nwant %s", got, tt.want)
		}
	}

	for _, id := range []string{"fn(int", "fn(int) x", `fn("t")`, "fn(int); DROP"} {
		g := Grant{Privilege: "execute", ResourceType: resourceFunction, Keyspace: "ks", Identifier: id, Grantee: "app"}
		if _, err := g.statement("GRANT", "TO"); err == nil {
			t.Errorf("function_name %q: expected an error", id)
		}
	}
}
