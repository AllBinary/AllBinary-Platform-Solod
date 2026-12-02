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
// jpackage org.allbinary.logic.visual.theme
// jclass ThemesData extends Object
// jfield ThemesData NAME
var ThemesData__sinit int64 = 0
var ThemesData__sv_instance int64 = 0
func ThemesData__sget_instance() int64 {
	ThemesData__clinit()
	return ThemesData__sv_instance
	return 0
}
func ThemesData__sset_instance(v int64) int64 {
	ThemesData__clinit()
	ThemesData__sv_instance = v
	return v
	return 0
}
func ThemesData__clinit() int64 {
	if (ThemesData__sinit != 0) {
		return 0
	}
	ThemesData__sinit = 1
	Object__clinit()
	ThemesData__sv_instance = ThemesData__new_0()
	return 0
	return 0
}
func ThemesData__initFields(this int64) int64 {
	ThemesData__uset_NAME(this, jr_literal(&jls_feb16efb3690, "THEMES_NAME"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ThemesData__s_getInstance_0() int64 {
	ThemesData__clinit()
	return ThemesData__sget_instance()
	return 0
	return 0
}
func ThemesData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ThemesData__initFields(this)
	return 0
	return 0
}
func ThemesData__new_0() int64 {
	ThemesData__clinit()
	var this int64 = jnew(jcid_ThemesData, jsize_ThemesData)
	_ = this
	ThemesData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_feb16efb3690 int64 = 0

