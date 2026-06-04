package profiles

import (
	"context"
	"fmt"
	"time"

	"encore.app/gemini"
)

//encore:service
type Service struct {
	gemini *gemini.Client
}

func initService() (*Service, error) {
	svc := &Service{gemini: gemini.NewClient()}
	ctx := context.Background()
	if err := svc.seedIfEmpty(ctx); err != nil {
		return nil, fmt.Errorf("seed: %w", err)
	}
	return svc, nil
}

var seedProfiles = []struct {
	name     string
	role     string
	industry string
	years    int
	bio      string
}{
	{"Sarah Chen", "Backend Engineer", "Finance", 8, "Senior backend engineer with 8 years building payment infrastructure at scale. Proficient in Go and Java with deep expertise in event-driven systems and distributed transactions. Previously at Stripe where she led the team that reduced payment failure rates by 23%. Currently looking for staff-level opportunities in fintech or crypto."},
	{"Marcus Webb", "Data Scientist", "Healthcare", 5, "Data scientist specializing in predictive models for patient outcomes and hospital resource planning. Works primarily in Python with sklearn and PyTorch. Built a readmission risk model at his current role that saved the hospital group an estimated $2M annually. Open to senior IC or team lead roles in health tech or biotech."},
	{"Aisha Patel", "Frontend Engineer", "E-commerce", 4, "Frontend engineer with a strong eye for design and 4 years building high-conversion shopping experiences. Expert in React, TypeScript, and performance optimization — reduced LCP by 40% at her current company. Has a background in graphic design that informs her component architecture decisions. Seeking roles where design and engineering intersect."},
	{"James Okafor", "DevOps Engineer", "Logistics", 7, "DevOps engineer with 7 years managing Kubernetes clusters across multi-cloud environments for supply chain systems. Deep experience with Terraform, Helm, and GitOps workflows using ArgoCD. Reduced infrastructure costs by 35% at his last role through right-sizing and spot instance strategies. Looking for senior platform engineering roles."},
	{"Priya Nair", "Data Engineer", "Software", 6, "Data engineer building real-time analytics pipelines for SaaS platforms using Apache Kafka and dbt. Proficient in Python, Spark, and Snowflake with a focus on data reliability and observability. Built the data platform from scratch at a Series B startup that now processes 2B events per day. Open to staff-level data engineering or analytics engineering roles."},
	{"Liam Torres", "Full Stack Engineer", "Education", 3, "Full stack engineer with 3 years building ed-tech platforms used by over 500K students. Comfortable across the stack with Next.js, Node.js, and PostgreSQL. Passionate about accessibility and has driven WCAG 2.1 AA compliance initiatives at every job. Looking for mission-driven teams in education or non-profit tech."},
	{"Sofia Andersen", "Engineering Manager", "Software", 10, "Engineering manager with 10 years in software, the last 4 leading teams of 8-15 engineers at a Series C SaaS company. Strong technical background in distributed systems before transitioning to management. Has shipped 3 major product re-architectures on time and under budget. Seeking VP of Engineering or Director roles at growth-stage startups."},
	{"Kevin Zhang", "Security Engineer", "Cybersecurity", 9, "Security engineer specializing in application and cloud security with 9 years of experience. Certified OSCP and AWS Security Specialty holder. Led red team engagements that uncovered critical vulnerabilities in Fortune 500 clients. Currently building internal security tooling at a fintech firm and seeking senior security architect roles."},
	{"Nina Brooks", "Product Manager", "Media", 6, "Product manager with 6 years launching consumer media products with millions of MAU. Deep experience in content discovery, recommendation algorithms, and monetization. Worked cross-functionally with engineering, design, and data teams to grow DAU by 80% in 18 months. Looking for a head of product role at a digital media or creator economy company."},
	{"Daniel Russo", "Software Engineer", "Gaming", 4, "Software engineer focused on real-time multiplayer systems and game server architecture. Built backend infrastructure for competitive online games supporting 100K concurrent players. Experienced in C++, Go, and low-latency networking. Excited by roles at gaming studios or companies building real-time infrastructure."},
	{"Yuki Tanaka", "Data Scientist", "Finance", 7, "Quantitative data scientist with 7 years building risk and fraud models for financial institutions. Expert in Python, R, and SQL with strong statistical modeling background including Bayesian methods and time series. Developed a fraud detection model that saved $15M annually at a major bank. Open to quant research or ML engineering roles in fintech."},
	{"Omar Hassan", "Backend Engineer", "Healthcare", 5, "Backend engineer specializing in FHIR-compliant healthcare APIs and EHR integrations. 5 years building HIPAA-compliant systems in Go and Python. Designed a data interoperability layer now used by 200+ hospital systems. Interested in senior backend roles at digital health or health infrastructure companies."},
	{"Chloe Martin", "Frontend Engineer", "Software", 2, "Frontend engineer 2 years into her career with a strong focus on component systems and design tokens. Built and maintains a component library used by 30+ engineers at her current company. Passionate about developer experience and has contributed to open source projects in the React ecosystem. Looking for mid-level frontend roles at product companies."},
	{"Andre Silva", "DevOps Engineer", "Finance", 8, "Site reliability engineer with 8 years keeping financial systems at five-nines availability. Deep Kubernetes and Istio expertise with experience managing service meshes at scale. Authored internal tooling that cut mean time to recovery by 60% during incidents. Seeking SRE lead or platform engineering manager roles."},
	{"Rachel Kim", "Engineering Manager", "E-commerce", 11, "Engineering manager with 11 years in e-commerce, currently leading a 20-person engineering org at a mid-size retailer. Specializes in checkout and payments infrastructure, having overseen 3 complete platform rewrites. Strong hiring background — built two engineering teams from zero to 15. Looking for VP Engineering roles at commerce or marketplace companies."},
	{"Ben Fletcher", "Data Engineer", "Logistics", 4, "Data engineer with 4 years building warehouse and supply chain analytics pipelines. Proficient in dbt, Airflow, and BigQuery with hands-on experience instrumenting IoT sensor data. Reduced reporting latency from days to minutes by migrating from batch to streaming at his current role. Interested in data platform or analytics engineering positions."},
	{"Isabella Romero", "Product Manager", "Healthcare", 8, "Product manager with 8 years building clinical decision support and patient engagement tools. Deep familiarity with FDA regulatory pathways and HIPAA. Launched a digital therapeutics product that achieved FDA Breakthrough Device designation. Seeking head of product roles at digital health or medtech companies."},
	{"Tyler Nguyen", "Full Stack Engineer", "Gaming", 5, "Full stack engineer with 5 years building game companion apps, leaderboards, and live ops tooling. Comfortable with React on the frontend and Node.js/Go on the backend. Built a live tournament management system used by 3 major esports organizations. Looking for senior full stack roles at gaming or live events companies."},
	{"Grace O'Brien", "Security Engineer", "E-commerce", 6, "Application security engineer with 6 years embedding security practices into e-commerce engineering teams. Led the shift-left security initiative that cut critical CVEs in production by 70%. Certified AWS Security Specialty and CSSLP. Seeking product security lead roles at high-growth e-commerce or marketplace companies."},
	{"Sam Park", "Software Engineer", "Consulting", 3, "Software engineer with 3 years building custom enterprise software at a top-tier consulting firm. Has delivered projects across finance, healthcare, and retail using Java and Python. Strong communicator who bridges technical and business stakeholder needs. Looking to transition to a product company in a mid-level IC role."},
	{"Fatima Al-Rashid", "Data Scientist", "E-commerce", 6, "Data scientist with 6 years building recommendation systems and personalization models for retail platforms. Expert in collaborative filtering, NLP-driven product discovery, and A/B experimentation. Her recommendation engine improvements drove a 15% lift in average order value. Seeking senior DS or ML engineering roles at e-commerce or marketplace companies."},
	{"Chris Whitfield", "Backend Engineer", "Software", 6, "Backend engineer with 6 years building developer-facing APIs and platform services. Deep Go expertise and strong opinions on API design, versioning, and documentation. Built and maintained an internal GraphQL federation layer used by 50+ services. Interested in platform engineering or developer experience roles."},
	{"Maya Johnson", "DevOps Engineer", "Education", 5, "DevOps engineer with 5 years managing cloud infrastructure for ed-tech platforms serving millions of students. Comfortable with AWS, GCP, and Kubernetes with a focus on cost optimization and observability. Reduced infrastructure spend by 40% through reserved instance strategies at her current company. Open to senior DevOps or cloud engineering roles."},
	{"Ethan Caldwell", "Product Manager", "Software", 7, "Product manager with 7 years shipping developer tools and API platforms. Obsessed with developer experience metrics and has a technical background in software engineering. Led the launch of a developer portal that grew API adoption by 120% in one year. Looking for head of product roles at developer tooling or infrastructure companies."},
	{"Laura Vance", "Data Engineer", "Healthcare", 8, "Senior data engineer with 8 years building clinical and claims data pipelines for payers and providers. Expert in Spark, Databricks, and healthcare data standards like HL7 and FHIR. Designed a claims normalization pipeline processing 10M records daily. Seeking staff data engineer or data architect roles in health tech."},
	{"Aaron Mitchell", "Full Stack Engineer", "Finance", 6, "Full stack engineer with 6 years building trading dashboards and portfolio management tools for asset management firms. Strong React and Python background with familiarity in time series databases and financial data APIs. Built a real-time P&L reporting system used by 200+ portfolio managers. Looking for senior full stack roles in fintech or wealth tech."},
	{"Zoe Campbell", "Engineering Manager", "Gaming", 7, "Engineering manager with 7 years in gaming, currently leading a backend team building live ops infrastructure for a top mobile game studio. Strong technical background in distributed systems and game server architecture. Has grown and retained high-performing teams in competitive markets. Seeking director-level roles at gaming or interactive entertainment companies."},
	{"Noah Edwards", "Security Engineer", "Software", 4, "Security engineer with 4 years focusing on cloud security posture management and DevSecOps practices. Built internal tooling to continuously monitor and remediate misconfigurations across AWS and GCP. AWS Certified Security Specialty and Google Professional Cloud Security Engineer certified. Seeking senior cloud security or DevSecOps roles at high-growth SaaS companies."},
	{"Hannah Scott", "Data Scientist", "Media", 5, "Data scientist with 5 years building content performance models and audience segmentation systems for digital publishers. Expert in Python, SQL, and NLP for text content analysis. Her content recommendation model increased user time-on-site by 25% at her current media company. Open to senior DS or ML roles in media, content, or creator economy companies."},
	{"Carlos Mendez", "Backend Engineer", "Logistics", 7, "Backend engineer with 7 years building supply chain visibility and route optimization systems. Deep expertise in Go, PostgreSQL, and geospatial data with hands-on experience in OSRM and PostGIS. Rebuilt the core routing engine at his current company, cutting route calculation time by 80%. Looking for senior or staff backend roles at logistics or mobility companies."},
	{"Emma Clarke", "Product Manager", "Gaming", 5, "Product manager with 5 years launching live service features for mobile games with 10M+ MAU. Deep expertise in monetization, battle pass design, and in-game economy balance. Grew ARPU by 35% through a seasonal content calendar redesign. Seeking head of product or senior PM roles at mobile gaming or interactive entertainment companies."},
	{"Jack Murphy", "DevOps Engineer", "Cybersecurity", 6, "DevOps engineer with 6 years building secure, compliant infrastructure for cybersecurity product companies. Expert in hardening Kubernetes clusters, managing PKI infrastructure, and building SIEM integrations. Designed a zero-trust network architecture adopted across a 500-person engineering org. Looking for senior DevOps or security infrastructure roles."},
	{"Ava Johansson", "Software Engineer", "Healthcare", 3, "Software engineer 3 years into her career, focused on building HIPAA-compliant mobile and web applications for patient-facing care delivery. Comfortable in React Native and TypeScript on the frontend with Node.js backends. Strong collaborator who has driven two major accessibility improvements. Seeking mid-level software engineering roles in health tech or wellness."},
	{"Ryan O'Connor", "Data Engineer", "Media", 6, "Data engineer with 6 years building real-time content analytics and ad attribution pipelines for digital media companies. Proficient in Kafka, Flink, and Snowflake with strong experience in ad tech data models. Reduced ad reporting latency from 24h to sub-5-minute at his current company. Interested in senior data engineering roles at media or ad tech companies."},
	{"Lily Huang", "Frontend Engineer", "Healthcare", 4, "Frontend engineer with 4 years building clinical workflow tools and patient portals in React and TypeScript. Strong focus on accessibility, having led WCAG 2.2 AA compliance for an EHR-integrated portal used by 50K clinicians. Passionate about the intersection of UX and clinical outcomes. Looking for senior frontend roles at digital health or health IT companies."},
	{"Mason Turner", "Engineering Manager", "Consulting", 9, "Engineering manager with 9 years in software, the last 5 leading delivery for enterprise consulting engagements. Skilled at managing distributed teams across time zones and aligning technical delivery with client business goals. Has successfully delivered 12 enterprise transformation projects ranging from $2M to $15M. Seeking VP Engineering or delivery director roles at technology consultancies."},
	{"Nadia Volkov", "Data Scientist", "Cybersecurity", 6, "Data scientist with 6 years building anomaly detection and threat intelligence models for enterprise security products. Expert in unsupervised learning, graph neural networks, and behavioral analytics. Her user entity behavior analytics model reduced false positive rates by 60% at her current company. Open to senior DS or ML engineer roles at cybersecurity or risk analytics companies."},
	{"Felix Wagner", "Backend Engineer", "E-commerce", 9, "Senior backend engineer with 9 years building high-throughput e-commerce platforms handling Black Friday traffic spikes. Expert in Java, Go, and event-driven architecture using Kafka. Led the re-platforming of a checkout system that now processes $500M in annual GMV. Looking for staff or principal engineer roles at commerce or marketplace companies."},
	{"Stella Park", "Full Stack Engineer", "Software", 4, "Full stack engineer with 4 years building SaaS products in the developer tooling space. Equally comfortable in React and Go, with a strong focus on product quality and end-to-end testing. Has shipped 5 major features as a core contributor on an open source project with 8K GitHub stars. Seeking senior full stack roles at developer tooling or infrastructure-as-a-service companies."},
	{"Damian Clark", "Product Manager", "Logistics", 6, "Product manager with 6 years building logistics and last-mile delivery software. Deep domain knowledge in route optimization, carrier integrations, and warehouse management systems. Led the launch of a delivery tracking product adopted by 50 enterprise shippers. Looking for senior PM or head of product roles at logistics tech or supply chain companies."},
	{"Hana Suzuki", "Data Engineer", "Gaming", 5, "Data engineer with 5 years building player analytics and live ops data pipelines for online games. Proficient in Spark, dbt, and BigQuery with experience instrumenting in-game event tracking at scale. Designed a real-time player churn prediction pipeline that improved D7 retention by 12%. Interested in senior data engineering roles at gaming or consumer app companies."},
	{"Oliver Banks", "Security Engineer", "Finance", 7, "Financial services security engineer with 7 years specializing in SOC 2 and PCI-DSS compliance programs. Experience running internal red team exercises, managing SIEM platforms, and training engineering teams on secure coding practices. CISSP and Offensive Security certified. Seeking senior security engineer or security architect roles at fintech or banking companies."},
	{"Mei Chen", "Software Engineer", "Education", 5, "Software engineer with 5 years building adaptive learning platforms and assessment engines in Python and TypeScript. Strong interest in system design and has led the architecture of a real-time quiz engine serving 1M+ students. Active contributor to open source ed-tech tooling. Looking for senior software engineering roles at ed-tech or learning-focused product companies."},
	{"Patrick Ryan", "DevOps Engineer", "Software", 7, "Senior DevOps engineer with 7 years building developer platforms and internal tooling at high-growth SaaS companies. Expert in GitHub Actions, Buildkite, and internal developer portals using Backstage. Cut CI/CD cycle times by 50% at his last two companies through pipeline refactoring and caching strategies. Seeking senior DevOps or platform engineering lead roles."},
	{"Aria Patel", "Data Scientist", "Education", 4, "Data scientist with 4 years building learning outcome prediction models and personalized curriculum recommendation systems. Background in cognitive science and education research informs her model design. Built an adaptive pacing model that improved course completion rates by 22% at her current ed-tech company. Open to senior DS roles in education technology or social impact tech."},
	{"Leo Fischer", "Full Stack Engineer", "Cybersecurity", 6, "Full stack engineer with 6 years building security product UIs and API integrations at cybersecurity companies. Deep React and Node.js experience with strong familiarity in OAuth, SSO, and enterprise identity integrations. Built the self-service admin portal used by 2000+ enterprise security teams. Looking for senior full stack roles at security or compliance SaaS companies."},
	{"Mia Thompson", "Engineering Manager", "Healthcare", 8, "Engineering manager with 8 years in health tech, currently leading a team of 12 engineers building clinical decision support tools. Strong background in regulated software development under FDA QSR and IEC 62304. Has led 2 FDA 510(k) submissions on software-involved medical devices. Seeking director of engineering roles at digital health, medtech, or health IT companies."},
	{"Caleb Wright", "Backend Engineer", "Consulting", 4, "Backend engineer with 4 years delivering API and integration work for enterprise consulting clients across retail, finance, and government verticals. Proficient in Java Spring Boot and Python FastAPI with experience in legacy system modernization. Strong technical writer who has authored internal API standards adopted firm-wide. Looking to transition to a product company in a senior backend role."},
	{"Sophie Laurent", "Product Manager", "E-commerce", 9, "Senior product manager with 9 years in e-commerce, specializing in search, discovery, and merchandising systems. Drove a 28% increase in search conversion by rebuilding the product ranking model with the ML team. Strong data literacy — comfortable writing SQL and analyzing experiments independently. Seeking director of product or CPO roles at retail or marketplace companies."},
	{"Jordan Lee", "Data Engineer", "Software", 3, "Data engineer 3 years into her career building event tracking and analytics infrastructure for B2B SaaS companies. Proficient in Python, dbt, and Segment with experience setting up data governance frameworks from scratch. Built a data quality monitoring system that reduced broken dashboard incidents by 80%. Open to mid-level data engineering or analytics engineering roles at product companies."},
}

func (s *Service) seedIfEmpty(ctx context.Context) error {
	// Insert profiles if the table is empty
	var count int
	if err := db.QueryRow(ctx, `SELECT COUNT(*) FROM profiles`).Scan(&count); err != nil {
		return err
	}
	if count == 0 {
		for i, p := range seedProfiles {
			id := fmt.Sprintf("profile-%03d", i+1)
			if _, err := db.Exec(ctx, `
				INSERT INTO profiles (id, name, role, industry, years_exp, bio)
				VALUES ($1, $2, $3, $4, $5, $6)
				ON CONFLICT (id) DO NOTHING
			`, id, p.name, p.role, p.industry, p.years, p.bio); err != nil {
				return fmt.Errorf("insert %s: %w", id, err)
			}
		}
	}

	// Embed any profiles that are missing embeddings
	rows, err := db.Query(ctx, `SELECT id, bio FROM profiles WHERE embedding IS NULL ORDER BY id`)
	if err != nil {
		return err
	}
	defer rows.Close()

	type row struct{ id, bio string }
	var toEmbed []row
	for rows.Next() {
		var r row
		if err := rows.Scan(&r.id, &r.bio); err != nil {
			return err
		}
		toEmbed = append(toEmbed, r)
	}
	rows.Close()

	for _, r := range toEmbed {
		vec, err := s.gemini.Embed(ctx, r.bio)
		if err != nil {
			return fmt.Errorf("embed %s: %w", r.id, err)
		}
		if _, err := db.Exec(ctx,
			`UPDATE profiles SET embedding = $1::vector WHERE id = $2`,
			pgvectorLiteral(vec), r.id,
		); err != nil {
			return fmt.Errorf("store embedding %s: %w", r.id, err)
		}
		time.Sleep(100 * time.Millisecond)
	}
	return nil
}

func pgvectorLiteral(v []float32) string {
	b := make([]byte, 0, len(v)*10)
	b = append(b, '[')
	for i, f := range v {
		if i > 0 {
			b = append(b, ',')
		}
		b = fmt.Appendf(b, "%f", f)
	}
	b = append(b, ']')
	return string(b)
}
