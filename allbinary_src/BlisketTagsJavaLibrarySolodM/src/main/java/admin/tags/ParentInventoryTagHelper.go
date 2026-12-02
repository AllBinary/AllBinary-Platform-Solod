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
// jpackage admin.tags
// jclass ParentInventoryTagHelper extends Object
var ParentInventoryTagHelper__sinit int64 = 0
var ParentInventoryTagHelper__sv_instance int64 = 0
func ParentInventoryTagHelper__sget_instance() int64 {
	ParentInventoryTagHelper__clinit()
	return ParentInventoryTagHelper__sv_instance
	return 0
}
func ParentInventoryTagHelper__sset_instance(v int64) int64 {
	ParentInventoryTagHelper__clinit()
	ParentInventoryTagHelper__sv_instance = v
	return v
	return 0
}
func ParentInventoryTagHelper__clinit() int64 {
	if (ParentInventoryTagHelper__sinit != 0) {
		return 0
	}
	ParentInventoryTagHelper__sinit = 1
	Object__clinit()
	ParentInventoryTagHelper__sv_instance = ParentInventoryTagHelper__new_0()
	return 0
	return 0
}
func ParentInventoryTagHelper__initFields(this int64) int64 {
	return 0
	return 0
}
func ParentInventoryTagHelper__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return ParentInventoryTagHelper__initFields(this)
	return 0
}
func ParentInventoryTagHelper__new_0() int64 {
	ParentInventoryTagHelper__clinit()
	var this int64 = jnew(jcid_ParentInventoryTagHelper, jsize_ParentInventoryTagHelper)
	_ = this
	ParentInventoryTagHelper__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ParentInventoryTagHelper__s_getInstance_0() int64 {
	ParentInventoryTagHelper__clinit()
	return ParentInventoryTagHelper__sget_instance()
	return 0
	return 0
}
func ParentInventoryTagHelper__m_isValid_2__pOO(this int64, p_tagClass int64, p_parentTag int64) int64 {
	var l_tagClass int64 = p_tagClass
	_ = l_tagClass
	var l_parentTag int64 = p_parentTag
	_ = l_parentTag
	if jt(jb((l_parentTag == 0))) {
		jthrow(Exception__new_1(jr_literal(&jls_5c016ff91a8c, "Must have parent tag.")))
		if (jexc != 0) {
			return 0
		}
	} else if jt(jnot((jb(jisa(jclass(l_parentTag), jcid_HelperTag))))) {
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_8d3c618423a7, "Must have at least a "))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_30e88d984769, "tags.HelperTag"))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_c3d13af8ad45, " as parent"))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_84085e60d3e5, "and not: "))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jr_classNameOf(l_parentTag))
		if (jexc != 0) {
			return 0
		}
		jthrow(Exception__new_1(jm_toString_0(l_stringBuffer)))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
var jls_5c016ff91a8c int64 = 0
var jls_8d3c618423a7 int64 = 0
var jls_30e88d984769 int64 = 0
var jls_c3d13af8ad45 int64 = 0
var jls_84085e60d3e5 int64 = 0

