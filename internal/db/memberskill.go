package db

// MemberSkillShown is whether the holder m of an organization member skill shows their skills
const MemberSkillShown = `NOT EXISTS (SELECT 1 FROM thunderdome.organization_member_profile hp
	WHERE hp.organization_id = m.organization_id AND hp.user_id = m.user_id AND NOT hp.show_skills)`
