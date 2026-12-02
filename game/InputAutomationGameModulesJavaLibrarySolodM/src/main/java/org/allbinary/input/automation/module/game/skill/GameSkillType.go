//
// *
// * AllBinary Open License Version 1
// * Copyright (c) 2011 AllBinary
// * 
// * By agreeing to this license you and any business entity you represent are
// * legally bound to the AllBinary Open License Version 1 legal agreement.
// * 
// * You may obtain the AllBinary Open License Version 1 legal agreement from
// * AllBinary or the root directory of AllBinary's AllBinary Platform repository.
// * 
// * Created By: Travis Berthelot
// *  
// 
// Generated Code Do Not Modify
// jpackage org.allbinary.input.automation.module.game.skill
// jclass GameSkillType extends Object
// jfield GameSkillType SPELL_GAME_SKILL_TYPE name
var GameSkillType__sinit int64 = 0
var GameSkillType__sv_MANA int64 = 0
func GameSkillType__sget_MANA() int64 {
	GameSkillType__clinit()
	return GameSkillType__sv_MANA
	return 0
}
func GameSkillType__sset_MANA(v int64) int64 {
	GameSkillType__clinit()
	GameSkillType__sv_MANA = v
	return v
	return 0
}
var GameSkillType__sv_REPLENISH int64 = 0
func GameSkillType__sget_REPLENISH() int64 {
	GameSkillType__clinit()
	return GameSkillType__sv_REPLENISH
	return 0
}
func GameSkillType__sset_REPLENISH(v int64) int64 {
	GameSkillType__clinit()
	GameSkillType__sv_REPLENISH = v
	return v
	return 0
}
var GameSkillType__sv_TIMED int64 = 0
func GameSkillType__sget_TIMED() int64 {
	GameSkillType__clinit()
	return GameSkillType__sv_TIMED
	return 0
}
func GameSkillType__sset_TIMED(v int64) int64 {
	GameSkillType__clinit()
	GameSkillType__sv_TIMED = v
	return v
	return 0
}
var GameSkillType__sv_ATTACK int64 = 0
func GameSkillType__sget_ATTACK() int64 {
	GameSkillType__clinit()
	return GameSkillType__sv_ATTACK
	return 0
}
func GameSkillType__sset_ATTACK(v int64) int64 {
	GameSkillType__clinit()
	GameSkillType__sv_ATTACK = v
	return v
	return 0
}
var GameSkillType__sv_TRANSPORT int64 = 0
func GameSkillType__sget_TRANSPORT() int64 {
	GameSkillType__clinit()
	return GameSkillType__sv_TRANSPORT
	return 0
}
func GameSkillType__sset_TRANSPORT(v int64) int64 {
	GameSkillType__clinit()
	GameSkillType__sv_TRANSPORT = v
	return v
	return 0
}
func GameSkillType__clinit() int64 {
	if (GameSkillType__sinit != 0) {
		return 0
	}
	GameSkillType__sinit = 1
	Object__clinit()
	GameSkillType__sv_MANA = GameSkillType__new_1(jr_literal(&jls_fd04d33a5abf, "Mana"))
	GameSkillType__sv_REPLENISH = GameSkillType__new_1(jr_literal(&jls_e5da74139d8e, "Replenish"))
	GameSkillType__sv_TIMED = GameSkillType__new_1(jr_literal(&jls_b392a263ecf8, "Timed"))
	GameSkillType__sv_ATTACK = GameSkillType__new_1(jr_literal(&jls_219cd851dcbb, "Attack"))
	GameSkillType__sv_TRANSPORT = GameSkillType__new_1(jr_literal(&jls_f3490d911e5e, "Transport"))
	return 0
	return 0
}
func GameSkillType__initFields(this int64) int64 {
	GameSkillType__uset_SPELL_GAME_SKILL_TYPE(this, jr_literal(&jls_b0c7bb4ee90f, "SpellGameSkillType: "))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func GameSkillType__init_1(this int64, p_name int64) int64 {
	var l_name int64 = p_name
	_ = l_name
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	GameSkillType__initFields(this)
	jm_setName_1__hS(this, l_name)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func GameSkillType__new_1(p_name int64) int64 {
	GameSkillType__clinit()
	var this int64 = jnew(jcid_GameSkillType, jsize_GameSkillType)
	_ = this
	GameSkillType__init_1(this, p_name)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func GameSkillType__m_getName_0(this int64) int64 {
	return GameSkillType__uget_name(this)
	return 0
	return 0
}
func GameSkillType__m_setName_1__pS(this int64, p_name int64) int64 {
	var l_name int64 = p_name
	_ = l_name
	GameSkillType__uset_name(this, l_name)
	return 0
	return 0
}
func GameSkillType__m_toString_0(this int64) int64 {
	return jr_concat(GameSkillType__uget_SPELL_GAME_SKILL_TYPE(this), jm_getName_0(this))
	return 0
	return 0
}
var jls_fd04d33a5abf int64 = 0
var jls_e5da74139d8e int64 = 0
var jls_b392a263ecf8 int64 = 0
var jls_219cd851dcbb int64 = 0
var jls_f3490d911e5e int64 = 0
var jls_b0c7bb4ee90f int64 = 0

