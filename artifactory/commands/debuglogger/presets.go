package debuglogger

const (
	CategoryPackageManagers = "package-managers"
	CategoryInternal        = "internal"
	CategorySecurity        = "security"

	DefaultTimerSeconds        = 3600 // 1 hour for non-verbose presets
	VerboseDefaultTimerSeconds = 300  // 5 minutes for verbose presets

	debugLoggersAPI        = "artifactory/api/system/debug/loggers"
	minArtifactoryVersion  = "7.77.0"
)

// LoggerEntry holds a logger name and its recommended debug level.
type LoggerEntry struct {
	Name  string
	Level string
}

// Preset is a named group of loggers for a specific feature area.
type Preset struct {
	ID          string
	Category    string
	Description string
	// Verbose marks presets whose output is extremely noisy; --force is required to set them.
	Verbose bool
	Loggers []LoggerEntry
}

// Presets is the full catalog sourced from the Artifactory 7.x logback.xml reference guide.
// Access loggers are intentionally excluded (TODO: add in a follow-up PR).
var Presets = map[string]Preset{
	// ── Package Managers ──────────────────────────────────────────────────
	"alpine": {
		ID: "alpine", Category: CategoryPackageManagers,
		Description: "Alpine package metadata calculation and indexing",
		Loggers: []LoggerEntry{
			{"org.jfrog.repomd.alpine", "debug"},
			{"org.artifactory.addon.alpine", "debug"},
			{"com.jfrog.ph.alpine", "debug"},
		},
	},
	"maven": {
		ID: "maven", Category: CategoryPackageManagers,
		Description: "Maven metadata calculation and upload/download events",
		Loggers: []LoggerEntry{
			{"org.artifactory.maven", "debug"},
		},
	},
	"docker": {
		ID: "docker", Category: CategoryPackageManagers,
		Description: "Docker and OCI image push/pull and metadata events",
		Loggers: []LoggerEntry{
			{"org.jfrog.repomd.docker", "trace"},
			{"org.artifactory.addon.docker", "trace"},
			{"org.artifactory.addon.oci", "debug"},
		},
	},
	"npm": {
		ID: "npm", Category: CategoryPackageManagers,
		Description: "NPM metadata extraction, indexing, upload/download",
		Loggers: []LoggerEntry{
			{"org.jfrog.metadata.extractor", "debug"},
			{"org.jfrog.metadata.writer", "debug"},
			{"org.artifactory.addon.npm", "debug"},
			{"org.jfrog.repomd.npm", "debug"},
			{"com.jfrog.ph.npm", "debug"},
		},
	},
	"rpm": {
		ID: "rpm", Category: CategoryPackageManagers,
		Description: "RPM/Yum metadata calculation and re-indexing",
		Loggers: []LoggerEntry{
			{"org.jfrog.metadata.extractor", "debug"},
			{"org.jfrog.metadata.writer", "debug"},
			{"org.artifactory.addon.yum", "debug"},
		},
	},
	"rpm-advanced": {
		ID: "rpm-advanced", Category: CategoryPackageManagers,
		Description: "Detailed RPM metadata calculation with timestamps (use to diagnose re-index delays)",
		Verbose:     true,
		Loggers: []LoggerEntry{
			{"org.jfrog.metadata", "trace"},
			{"org.artifactory.addon.yum", "trace"},
		},
	},
	"debian": {
		ID: "debian", Category: CategoryPackageManagers,
		Description: "Debian/APT metadata calculation and indexing events",
		Loggers: []LoggerEntry{
			{"org.jfrog.repomd.debian", "debug"},
			{"org.artifactory.addon.debian", "debug"},
			{"org.artifactory.addon.dpkgcommon", "debug"},
		},
	},
	"cran": {
		ID: "cran", Category: CategoryPackageManagers,
		Description: "CRAN (R) package metadata and indexing events",
		Loggers: []LoggerEntry{
			{"org.artifactory.addon.cran", "debug"},
			{"com.jfrog.ph.cran", "debug"},
		},
	},
	"conan": {
		ID: "conan", Category: CategoryPackageManagers,
		Description: "Conan C/C++ package metadata and upload/download",
		Loggers: []LoggerEntry{
			{"org.jfrog.repomd.conan", "debug"},
			{"org.artifactory.addon.conan", "debug"},
		},
	},
	"rubygems": {
		ID: "rubygems", Category: CategoryPackageManagers,
		Description: "RubyGems metadata extraction and indexing",
		Loggers: []LoggerEntry{
			{"org.artifactory.addon.gems", "debug"},
			{"org.jfrog.metadata.extractor", "debug"},
			{"org.jfrog.metadata.writer", "debug"},
		},
	},
	"pypi": {
		ID: "pypi", Category: CategoryPackageManagers,
		Description: "PyPI package indexing, upload/download, and metadata extraction",
		Loggers: []LoggerEntry{
			{"org.artifactory.addon.pypi", "debug"},
			{"com.jfrog.ph.pypi", "debug"},
			{"org.jfrog.repomd.pypi.indexer", "debug"},
			{"org.jfrog.repomd.pypi.PypiMetadataExtractor", "debug"},
		},
	},
	"conda": {
		ID: "conda", Category: CategoryPackageManagers,
		Description: "Conda package metadata and repository events",
		Loggers: []LoggerEntry{
			{"org.artifactory.addon.conda", "debug"},
			{"com.jfrog.ph.conda", "debug"},
		},
	},
	"nuget": {
		ID: "nuget", Category: CategoryPackageManagers,
		Description: "NuGet package metadata and feed events",
		Loggers: []LoggerEntry{
			{"org.artifactory.addon.nuget", "debug"},
			{"com.jfrog.ph.nuget", "debug"},
		},
	},
	"golang": {
		ID: "golang", Category: CategoryPackageManagers,
		Description: "Go module proxy events and metadata",
		Loggers: []LoggerEntry{
			{"org.artifactory.addon.go", "debug"},
			{"org.jfrog.repomd.go", "debug"},
		},
	},
	"terraform": {
		ID: "terraform", Category: CategoryPackageManagers,
		Description: "Terraform registry module and provider events",
		Loggers: []LoggerEntry{
			{"org.artifactory.addon.terraform", "debug"},
			{"org.jfrog.repomd.terraform", "debug"},
		},
	},
	"helm": {
		ID: "helm", Category: CategoryPackageManagers,
		Description: "Helm chart repository index and push/pull events",
		Loggers: []LoggerEntry{
			{"org.artifactory.addon.helm", "trace"},
			{"com.jfrog.ph.helm", "trace"},
		},
	},
	"cocoapods": {
		ID: "cocoapods", Category: CategoryPackageManagers,
		Description: "CocoaPods pod specification and download events",
		Loggers: []LoggerEntry{
			{"org.artifactory.addon.cocoapods", "trace"},
		},
	},
	"cargo": {
		ID: "cargo", Category: CategoryPackageManagers,
		Description: "Cargo (Rust) crate metadata and publish events",
		Loggers: []LoggerEntry{
			{"org.artifactory.addon.cargo", "debug"},
			{"org.jfrog.repomd.cargo", "debug"},
		},
	},
	"puppet": {
		ID: "puppet", Category: CategoryPackageManagers,
		Description: "Puppet Forge module download and metadata events",
		Loggers: []LoggerEntry{
			{"org.artifactory.addon.puppet.PuppetAddon", "trace"},
			{"org.artifactory.addon.puppet.PuppetInfo", "trace"},
			{"org.jfrog.repomd.puppet", "trace"},
		},
	},
	"huggingface": {
		ID: "huggingface", Category: CategoryPackageManagers,
		Description: "HuggingFace ML model repository events (added in 7.69)",
		Loggers: []LoggerEntry{
			{"com.jfrog.ph.mlmodel", "debug"},
		},
	},
	"composer": {
		ID: "composer", Category: CategoryPackageManagers,
		Description: "PHP Composer metadata calculation and re-indexing",
		Loggers: []LoggerEntry{
			{"org.jfrog.metadata.extractor", "trace"},
			{"org.jfrog.metadata.writer", "trace"},
			{"org.artifactory.addon.composer", "trace"},
			{"org.jfrog.repomd.composer", "trace"},
		},
	},
	"opkg": {
		ID: "opkg", Category: CategoryPackageManagers,
		Description: "OpenWRT opkg package metadata events",
		Loggers: []LoggerEntry{
			{"org.artifactory.addon.opkg", "debug"},
			{"org.jfrog.repomd.opkg", "debug"},
		},
	},
	"nvidia-nim": {
		ID: "nvidia-nim", Category: CategoryPackageManagers,
		Description: "NVIDIA NIM model repository events",
		Loggers: []LoggerEntry{
			{"com.jfrog.ph.nimmodel", "debug"},
		},
	},

	// ── Internal Systems ─────────────────────────────────────────────────
	"jdbc": {
		ID: "jdbc", Category: CategoryInternal,
		Description: "Every SQL statement Artifactory executes, including duration (use on a non-production instance when possible)",
		Verbose:     true,
		Loggers: []LoggerEntry{
			{"org.jfrog.storage.JdbcHelper", "debug"},
		},
	},
	"http-diagnosis": {
		ID: "http-diagnosis", Category: CategoryInternal,
		Description: "Outgoing HTTP request headers, TLS, and proxy details (~50 lines per request — use briefly)",
		Verbose:     true,
		Loggers: []LoggerEntry{
			{"org.apache.http", "trace"},
		},
	},
	"hikari": {
		ID: "hikari", Category: CategoryInternal,
		Description: "HikariCP JDBC connection pool events (parent of jdbc)",
		Loggers: []LoggerEntry{
			{"com.zaxxer.hikari", "debug"},
		},
	},
	"ha": {
		ID: "ha", Category: CategoryInternal,
		Description: "HA propagation events between cluster nodes",
		Loggers: []LoggerEntry{
			{"org.artifactory.addon.ha", "trace"},
		},
	},
	"support-bundle": {
		ID: "support-bundle", Category: CategoryInternal,
		Description: "Support bundle generation and download process",
		Loggers: []LoggerEntry{
			{"org.jfrog.support", "trace"},
			{"org.artifactory.addon.support", "trace"},
			{"org.artifactory.support", "trace"},
			{"java.io.File", "trace"},
			{"java.nio.file", "trace"},
			{"org.apache.commons.io.FileUtils", "trace"},
		},
	},
	"heartbeat": {
		ID: "heartbeat", Category: CategoryInternal,
		Description: "Artifactory heartbeat check-in events (several lines per heartbeat every few seconds)",
		Verbose:     true,
		Loggers: []LoggerEntry{
			{"org.artifactory.storage.db.servers.service.ArtifactoryHeartbeatServiceImpl", "debug"},
			{"org.artifactory.addon.ha", "trace"},
		},
	},
	"replication": {
		ID: "replication", Category: CategoryInternal,
		Description: "Classic push/pull replication events (pre-Federated Repositories)",
		Loggers: []LoggerEntry{
			{"org.artifactory.addon.replication.core", "trace"},
		},
	},
	"federated": {
		ID: "federated", Category: CategoryInternal,
		Description: "Federated repository sync details and shift events (legacy RTFS path)",
		Verbose:     true,
		Loggers: []LoggerEntry{
			{"org.artifactory.queue", "trace"},
			{"org.artifactory.addon.federated", "debug"},
			{"org.jfrog.storage.binstore.providers.federated.threads", "debug"},
			{"org.artifactory.addon.mirror", "debug"},
			{"org.artifactory.storage.db.event.dao.EventsDao", "debug"},
			{"org.artifactory.storage.db.event.service.EventsServiceImpl", "trace"},
		},
	},
	"jfconnect": {
		ID: "jfconnect", Category: CategoryInternal,
		Description: "Artifactory-side JFConnect microservice interactions",
		Loggers: []LoggerEntry{
			{"org.artifactory.addon.jfconnect.JFConnectServiceImpl", "trace"},
			{"org.jfrog.jfconnect.client", "trace"},
		},
	},
	"sharding": {
		ID: "sharding", Category: CategoryInternal,
		Description: "Sharding filestore read/write operations and logic",
		Loggers: []LoggerEntry{
			{"org.jfrog.storage.binstore.providers.sharding", "trace"},
		},
	},
	"sharding-cluster": {
		ID: "sharding-cluster", Category: CategoryInternal,
		Description: "Sharding-cluster / cluster-file-system filestore with remote binary provider",
		Loggers: []LoggerEntry{
			{"org.jfrog.storage.binstore.providers.tools", "trace"},
			{"org.jfrog.storage.binstore.client.RemoteBinaryProvider", "trace"},
		},
	},
	"http-pool": {
		ID: "http-pool", Category: CategoryInternal,
		Description: "Outbound HTTP connection pool usage per route (Access client, S3, etc.)",
		Loggers: []LoggerEntry{
			{"org.apache.http.impl.conn.PoolingHttpClientConnectionManager", "debug"},
		},
	},
	"quartz-tasks": {
		ID: "quartz-tasks", Category: CategoryInternal,
		Description: "Quartz scheduled task events and lock state in HA clusters",
		Verbose:     true,
		Loggers: []LoggerEntry{
			{"org.artifactory.schedule", "debug"},
		},
	},
	"data-transfer": {
		ID: "data-transfer", Category: CategoryInternal,
		Description: "JFrog CLI data-transfer plugin (transfer-files command) execution",
		Loggers: []LoggerEntry{
			{"dataTransfer", "debug"},
		},
	},
	"sumologic": {
		ID: "sumologic", Category: CategoryInternal,
		Description: "SumoLogic log forwarding events",
		Loggers: []LoggerEntry{
			{"org.artifactory.logging.sumo", "trace"},
		},
	},
	"aql": {
		ID: "aql", Category: CategoryInternal,
		Description: "AQL-to-SQL translation details",
		Loggers: []LoggerEntry{
			{"org.artifactory.storage.db.aql", "trace"},
		},
	},
	"cache-fs": {
		ID: "cache-fs", Category: CategoryInternal,
		Description: "Local Cache-FS / storage provider events",
		Loggers: []LoggerEntry{
			{"org.jfrog.storage.binstore.providers", "trace"},
		},
	},
	"nfs": {
		ID: "nfs", Category: CategoryInternal,
		Description: "NFS filestore persistence helper events",
		Loggers: []LoggerEntry{
			{"org.jfrog.storage.binstore.providers.tools.FilePersistenceHelper", "trace"},
		},
	},
	"general-search": {
		ID: "general-search", Category: CategoryInternal,
		Description: "General Artifactory request/search events",
		Loggers: []LoggerEntry{
			{"org.artifactory.request", "debug"},
		},
	},
	"file-locks": {
		ID: "file-locks", Category: CategoryInternal,
		Description: "Filesystem lock events when Artifactory writes to disk",
		Verbose:     true,
		Loggers: []LoggerEntry{
			{"org.artifactory.storage.fs.lock.SessionLockEntry", "trace"},
		},
	},
	"derby": {
		ID: "derby", Category: CategoryInternal,
		Description: "Derby database and Spring transaction manager events",
		Loggers: []LoggerEntry{
			{"org.artifactory.storage.db.spring.DbTransactionManager", "debug"},
			{"org.artifactory.storage.db.spring.ArtifactoryTomcatDataSource", "debug"},
		},
	},
	"watch-email": {
		ID: "watch-email", Category: CategoryInternal,
		Description: "Artifactory Watch and email notification events",
		Loggers: []LoggerEntry{
			{"org.artifactory.addon.event", "debug"},
			{"org.artifactory.api.mail", "debug"},
			{"org.artifactory.mail", "debug"},
		},
	},
	"gc": {
		ID: "gc", Category: CategoryInternal,
		Description: "Binary garbage collector (filestore delete) process — not JVM GC",
		Verbose:     true,
		Loggers: []LoggerEntry{
			{"org.jfrog.storage.binstore.ifc", "trace"},
			{"org.artifactory.sh.cleanup", "trace"},
		},
	},
	"retention": {
		ID: "retention", Category: CategoryInternal,
		Description: "Retention policy execution events",
		Loggers: []LoggerEntry{
			{"org.artifactory.addon.cleanup", "debug"},
		},
	},
	"cloud-s3": {
		ID: "cloud-s3", Category: CategoryInternal,
		Description: "S3 object storage upload/download/delete details (7.43+; use cloud-s3-legacy for older)",
		Loggers: []LoggerEntry{
			{"org.jfrog.type.s3", "debug"},
		},
	},
	"cloud-gcs": {
		ID: "cloud-gcs", Category: CategoryInternal,
		Description: "Google Cloud Storage upload/download/delete details",
		Loggers: []LoggerEntry{
			{"org.jfrog.type.googlecloud", "debug"},
		},
	},
	"cloud-azure": {
		ID: "cloud-azure", Category: CategoryInternal,
		Description: "Azure Blob Storage upload/download/delete details",
		Loggers: []LoggerEntry{
			{"org.jfrog.type.azureblobstorage", "debug"},
		},
	},
	"binarystore-servlet": {
		ID: "binarystore-servlet", Category: CategoryInternal,
		Description: "Binarystore servlet extra info for sharding-cluster",
		Loggers: []LoggerEntry{
			{"org.jfrog.storage.binstore.servlet", "info"},
		},
	},
	"leak-detector": {
		ID: "leak-detector", Category: CategoryInternal,
		Description: "InputStream leak detector — holds data in JVM heap for 7 days, remove promptly (7.7x+)",
		Verbose:     true,
		Loggers: []LoggerEntry{
			{"org.jfrog.storage.detector.openinputstream.OpenInputStreamDetector", "trace"},
		},
	},
	"user-plugins": {
		ID: "user-plugins", Category: CategoryInternal,
		Description: "User plugin loading and execution framework events",
		Loggers: []LoggerEntry{
			{"org.artifactory.addon.plugin", "trace"},
		},
	},
	"build-promotions": {
		ID: "build-promotions", Category: CategoryInternal,
		Description: "Build promotion artifact placement and lookup events",
		Loggers: []LoggerEntry{
			{"org.artifactory.build.BuildServiceImpl", "debug"},
		},
	},
	"build-deletions": {
		ID: "build-deletions", Category: CategoryInternal,
		Description: "Build deletion process details",
		Loggers: []LoggerEntry{
			{"org.artifactory.addon.build", "trace"},
		},
	},
	"sha256-migration": {
		ID: "sha256-migration", Category: CategoryInternal,
		Description: "SHA256 column migration job (relevant only for upgrades from pre-5.4.6)",
		Loggers: []LoggerEntry{
			{"org.artifactory.storage.jobs.migration", "trace"},
		},
	},
	"test-button": {
		ID: "test-button", Category: CategoryInternal,
		Description: "Remote repository 'Test' button connectivity check (uses different classes than http-diagnosis)",
		Loggers: []LoggerEntry{
			{"org.artifactory.ui.rest.service.admin.configuration.repositories.util.RemoteRepositoryTestUrl", "debug"},
		},
	},
	"import-export": {
		ID: "import-export", Category: CategoryInternal,
		Description: "Artifactory import/export process (writes to artifactory-import-export-log.log)",
		Loggers: []LoggerEntry{
			{"org.artifactory.repo.db.importexport", "trace"},
		},
	},
	"grpc": {
		ID: "grpc", Category: CategoryInternal,
		Description: "gRPC communication between Artifactory and the Access microservice",
		Verbose:     true,
		Loggers: []LoggerEntry{
			{"io.grpc", "trace"},
		},
	},
	"cold-storage": {
		ID: "cold-storage", Category: CategoryInternal,
		Description: "Cold Storage (Warm) retention and eviction events",
		Loggers: []LoggerEntry{
			{"org.artifactory.addon.retention.core", "debug"},
		},
	},

	// ── Security (Artifactory logback.xml only) ───────────────────────────
	"token-debug": {
		ID: "token-debug", Category: CategorySecurity,
		Description: "Access token exchange details between Artifactory and Access microservice (prints user token details — sensitive)",
		Verbose:     true,
		Loggers: []LoggerEntry{
			{"org.artifactory.security.db.apikey", "trace"},
			{"org.artifactory.storage.db.security.service.access", "trace"},
			{"org.jfrog.access.client.http.AccessHttpClient", "trace"},
		},
	},
	"saml-legacy": {
		ID: "saml-legacy", Category: CategorySecurity,
		Description: "SAML SSO sign-in events including decoded Assertion XML (use on Artifactory < 7.98; use Access SAML logger on 7.98+)",
		Loggers: []LoggerEntry{
			{"org.jfrog.access.saml", "debug"},
			{"org.opensaml.saml.saml2", "debug"},
			{"org.artifactory.addon.sso.saml", "debug"},
		},
	},
	"ldap-legacy": {
		ID: "ldap-legacy", Category: CategorySecurity,
		Description: "LDAP authentication debug logs for Artifactory 7.70 and below (use Access LDAP logger for 7.71+)",
		Loggers: []LoggerEntry{
			{"org.springframework.security.ldap", "trace"},
			{"org.artifactory.addon.ldap", "trace"},
			{"org.artifactory.security.ldap", "trace"},
			{"org.artifactory.webapp.servlet.AccessFilter", "trace"},
		},
	},
	"crowd": {
		ID: "crowd", Category: CategorySecurity,
		Description: "Atlassian Crowd/JIRA SSO login events on the Artifactory side",
		Loggers: []LoggerEntry{
			{"org.artifactory.addon.sso", "debug"},
			{"org.artifactory.security", "debug"},
		},
	},
	"oauth": {
		ID: "oauth", Category: CategorySecurity,
		Description: "GitHub, Google, or OpenID Connect login events",
		Loggers: []LoggerEntry{
			{"org.artifactory.addon.sso.oauth", "debug"},
		},
	},
	"http-sso": {
		ID: "http-sso", Category: CategorySecurity,
		Description: "HTTP SSO (Kerberos / external auth header) authentication events",
		Loggers: []LoggerEntry{
			{"org.artifactory.addon.sso.auth.http.ArtifactoryHttpSsoAuthenticationFilter", "debug"},
			{"org.artifactory.webapp.servlet.authentication.AuthenticationFilterUtils", "debug"},
		},
	},
}

// TODO: Add Access-microservice presets (Access JDBC, Access Federation, Access Communication,
// Access Token Debugger, OIDC, Access SAML, SCIM, JFrog Projects, Access Configuration Updates,
// Access Federation Logger). These require targeting $JF_HOME/etc/access/logback.xml via the
// Access debug API rather than the Artifactory one, so they need a separate command or a
// --service flag once that API is available.

// GetPresetsByCategory returns all presets whose Category matches the given value.
// Pass an empty string to get all presets.
func GetPresetsByCategory(category string) []Preset {
	var result []Preset
	for _, p := range Presets {
		if category == "" || p.Category == category {
			result = append(result, p)
		}
	}
	return result
}
