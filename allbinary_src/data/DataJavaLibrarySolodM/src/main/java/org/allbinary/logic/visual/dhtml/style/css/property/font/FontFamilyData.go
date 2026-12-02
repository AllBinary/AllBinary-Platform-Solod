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
// jpackage org.allbinary.logic.visual.dhtml.style.css.property.font
// jclass FontFamilyData extends Object
// jfield FontFamilyData NAME VALUE
var FontFamilyData__sinit int64 = 0
var FontFamilyData__sv_instance int64 = 0
func FontFamilyData__sget_instance() int64 {
	FontFamilyData__clinit()
	return FontFamilyData__sv_instance
	return 0
}
func FontFamilyData__sset_instance(v int64) int64 {
	FontFamilyData__clinit()
	FontFamilyData__sv_instance = v
	return v
	return 0
}
func FontFamilyData__clinit() int64 {
	if (FontFamilyData__sinit != 0) {
		return 0
	}
	FontFamilyData__sinit = 1
	Object__clinit()
	FontFamilyData__sv_instance = FontFamilyData__new_0()
	return 0
	return 0
}
func FontFamilyData__initFields(this int64) int64 {
	FontFamilyData__uset_NAME(this, jr_literal(&jls_cbddabc9cba3, "FONT_FAMILY_NAME"))
	if (jexc != 0) {
		return 0
	}
	FontFamilyData__uset_VALUE(this, jr_literal(&jls_e4be66212160, "font-family"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func FontFamilyData__s_getInstance_0() int64 {
	FontFamilyData__clinit()
	return FontFamilyData__sget_instance()
	return 0
	return 0
}
func FontFamilyData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	FontFamilyData__initFields(this)
	return 0
	return 0
}
func FontFamilyData__new_0() int64 {
	FontFamilyData__clinit()
	var this int64 = jnew(jcid_FontFamilyData, jsize_FontFamilyData)
	_ = this
	FontFamilyData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_cbddabc9cba3 int64 = 0
var jls_e4be66212160 int64 = 0

