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
// jpackage org.allbinary.business.category
// jclass CategoryData extends Object
// jfield CategoryData PARENT NAME PATH LABEL VIEW LEVEL REQUEST ROOTCATEGORY UNCRYPTED_EXTENSION ENCRYPTED_EXTENSION
var CategoryData__sinit int64 = 0
var CategoryData__sv_instance int64 = 0
func CategoryData__sget_instance() int64 {
	CategoryData__clinit()
	return CategoryData__sv_instance
	return 0
}
func CategoryData__sset_instance(v int64) int64 {
	CategoryData__clinit()
	CategoryData__sv_instance = v
	return v
	return 0
}
func CategoryData__clinit() int64 {
	if (CategoryData__sinit != 0) {
		return 0
	}
	CategoryData__sinit = 1
	Object__clinit()
	CategoryData__sv_instance = CategoryData__new_0()
	return 0
	return 0
}
func CategoryData__initFields(this int64) int64 {
	CategoryData__uset_PARENT(this, jr_literal(&jls_c974201a7020, "CATEGORY_PARENT"))
	if (jexc != 0) {
		return 0
	}
	CategoryData__uset_NAME(this, jr_literal(&jls_d0e29da8b141, "CATEGORY_NAME"))
	if (jexc != 0) {
		return 0
	}
	CategoryData__uset_PATH(this, jr_literal(&jls_b6b47f45d1d2, "CATEGORY_PATH"))
	if (jexc != 0) {
		return 0
	}
	CategoryData__uset_LABEL(this, jr_literal(&jls_cd8d773e2be5, "CATEGORY_LABEL"))
	if (jexc != 0) {
		return 0
	}
	CategoryData__uset_VIEW(this, jr_literal(&jls_91d61a154e65, "CATEGORY_VIEW_CATEGORY"))
	if (jexc != 0) {
		return 0
	}
	CategoryData__uset_LEVEL(this, jr_literal(&jls_6509244fe937, "CATEGORY_LEVEL"))
	if (jexc != 0) {
		return 0
	}
	CategoryData__uset_REQUEST(this, jr_literal(&jls_3ffe8a80707e, "request"))
	if (jexc != 0) {
		return 0
	}
	CategoryData__uset_ROOTCATEGORY(this, jr_literal(&jls_a04ef7d55493, "Category"))
	if (jexc != 0) {
		return 0
	}
	CategoryData__uset_UNCRYPTED_EXTENSION(this, jgetf_UNCRYPTED_EXTENSION(CommonDataFileStrings__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	CategoryData__uset_ENCRYPTED_EXTENSION(this, jgetf_ENCRYPTED_EXTENSION(CommonDataFileStrings__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CategoryData__s_getInstance_0() int64 {
	CategoryData__clinit()
	return CategoryData__sget_instance()
	return 0
	return 0
}
func CategoryData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	CategoryData__initFields(this)
	return 0
	return 0
}
func CategoryData__new_0() int64 {
	CategoryData__clinit()
	var this int64 = jnew(jcid_CategoryData, jsize_CategoryData)
	_ = this
	CategoryData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_c974201a7020 int64 = 0
var jls_d0e29da8b141 int64 = 0
var jls_b6b47f45d1d2 int64 = 0
var jls_cd8d773e2be5 int64 = 0
var jls_91d61a154e65 int64 = 0
var jls_6509244fe937 int64 = 0
var jls_3ffe8a80707e int64 = 0
var jls_a04ef7d55493 int64 = 0

