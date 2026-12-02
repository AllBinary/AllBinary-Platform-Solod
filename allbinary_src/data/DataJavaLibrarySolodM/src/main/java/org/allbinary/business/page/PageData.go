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
// jpackage org.allbinary.business.page
// jclass PageData extends Object
// jfield PageData NAME
var PageData__sinit int64 = 0
var PageData__sv_instance int64 = 0
func PageData__sget_instance() int64 {
	PageData__clinit()
	return PageData__sv_instance
	return 0
}
func PageData__sset_instance(v int64) int64 {
	PageData__clinit()
	PageData__sv_instance = v
	return v
	return 0
}
func PageData__clinit() int64 {
	if (PageData__sinit != 0) {
		return 0
	}
	PageData__sinit = 1
	Object__clinit()
	PageData__sv_instance = PageData__new_0()
	return 0
	return 0
}
func PageData__initFields(this int64) int64 {
	PageData__uset_NAME(this, jr_literal(&jls_4d159a056f52, "PAGE_NAME"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PageData__s_getInstance_0() int64 {
	PageData__clinit()
	return PageData__sget_instance()
	return 0
	return 0
}
func PageData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	PageData__initFields(this)
	return 0
	return 0
}
func PageData__new_0() int64 {
	PageData__clinit()
	var this int64 = jnew(jcid_PageData, jsize_PageData)
	_ = this
	PageData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_4d159a056f52 int64 = 0

