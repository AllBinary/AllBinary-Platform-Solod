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
// jpackage org.allbinary.data.tables.category
// jclass CategoryEntityFactory extends Object
// jfield CategoryEntityFactory logUtil
var CategoryEntityFactory__sinit int64 = 0
var CategoryEntityFactory__sv_instance int64 = 0
func CategoryEntityFactory__sget_instance() int64 {
	CategoryEntityFactory__clinit()
	return CategoryEntityFactory__sv_instance
	return 0
}
func CategoryEntityFactory__sset_instance(v int64) int64 {
	CategoryEntityFactory__clinit()
	CategoryEntityFactory__sv_instance = v
	return v
	return 0
}
func CategoryEntityFactory__clinit() int64 {
	if (CategoryEntityFactory__sinit != 0) {
		return 0
	}
	CategoryEntityFactory__sinit = 1
	Object__clinit()
	CategoryEntityFactory__sv_instance = CategoryEntityFactory__new_0()
	return 0
	return 0
}
func CategoryEntityFactory__initFields(this int64) int64 {
	CategoryEntityFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CategoryEntityFactory__s_getInstance_0() int64 {
	CategoryEntityFactory__clinit()
	return CategoryEntityFactory__sget_instance()
	return 0
	return 0
}
func CategoryEntityFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	CategoryEntityFactory__initFields(this)
	return 0
	return 0
}
func CategoryEntityFactory__new_0() int64 {
	CategoryEntityFactory__clinit()
	var this int64 = jnew(jcid_CategoryEntityFactory, jsize_CategoryEntityFactory)
	_ = this
	CategoryEntityFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func CategoryEntityFactory__m_getCategoryEntityInstance_0(this int64) int64 {
	for {
		return CategoryEntity__new_0()
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_commonStrings int64 = CommonStrings__s_getInstance_0()
		_ = l_commonStrings
		if (jexc != 0) {
			return 0
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_ENTITYFACTORYERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(CategoryEntityFactory__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jr_literal(&jls_947be71f76d9, "getCategoryEntityInstance()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_947be71f76d9 int64 = 0

