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
// jpackage org.allbinary.logic.visual.dhtml.style.css
// jclass CssElementData extends Object
// jfield CssElementData NAME
var CssElementData__sinit int64 = 0
var CssElementData__sv_instance int64 = 0
func CssElementData__sget_instance() int64 {
	CssElementData__clinit()
	return CssElementData__sv_instance
	return 0
}
func CssElementData__sset_instance(v int64) int64 {
	CssElementData__clinit()
	CssElementData__sv_instance = v
	return v
	return 0
}
func CssElementData__clinit() int64 {
	if (CssElementData__sinit != 0) {
		return 0
	}
	CssElementData__sinit = 1
	Object__clinit()
	CssElementData__sv_instance = CssElementData__new_0()
	return 0
	return 0
}
func CssElementData__initFields(this int64) int64 {
	CssElementData__uset_NAME(this, jr_literal(&jls_4f32ed1a936d, "CSS_ELEMENT_NAME"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CssElementData__s_getInstance_0() int64 {
	CssElementData__clinit()
	return CssElementData__sget_instance()
	return 0
	return 0
}
func CssElementData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	CssElementData__initFields(this)
	return 0
	return 0
}
func CssElementData__new_0() int64 {
	CssElementData__clinit()
	var this int64 = jnew(jcid_CssElementData, jsize_CssElementData)
	_ = this
	CssElementData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_4f32ed1a936d int64 = 0

