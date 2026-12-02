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
// jclass AbTagData extends Object
var AbTagData__sinit int64 = 0
var AbTagData__sv_PARENT int64 = 0
func AbTagData__sget_PARENT() int64 {
	AbTagData__clinit()
	return AbTagData__sv_PARENT
	return 0
}
func AbTagData__sset_PARENT(v int64) int64 {
	AbTagData__clinit()
	AbTagData__sv_PARENT = v
	return v
	return 0
}
func AbTagData__clinit() int64 {
	if (AbTagData__sinit != 0) {
		return 0
	}
	AbTagData__sinit = 1
	Object__clinit()
	AbTagData__sv_PARENT = jr_literal(&jls_29c543a27796, "TAG_PARENT")
	return 0
	return 0
}
func AbTagData__initFields(this int64) int64 {
	return 0
	return 0
}
func AbTagData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	AbTagData__initFields(this)
	return 0
	return 0
}
func AbTagData__new_0() int64 {
	AbTagData__clinit()
	var this int64 = jnew(jcid_AbTagData, jsize_AbTagData)
	_ = this
	AbTagData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_29c543a27796 int64 = 0

