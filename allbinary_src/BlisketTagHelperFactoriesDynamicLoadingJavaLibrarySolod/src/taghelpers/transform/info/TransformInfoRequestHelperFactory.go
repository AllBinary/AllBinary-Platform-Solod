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
// jpackage taghelpers.transform.info
// jclass TransformInfoRequestHelperFactory extends Object implements TagHelperFactoryInterface
var TransformInfoRequestHelperFactory__sinit int64 = 0
var TransformInfoRequestHelperFactory__sv_CLASSNAME int64 = 0
func TransformInfoRequestHelperFactory__sget_CLASSNAME() int64 {
	TransformInfoRequestHelperFactory__clinit()
	return TransformInfoRequestHelperFactory__sv_CLASSNAME
	return 0
}
func TransformInfoRequestHelperFactory__sset_CLASSNAME(v int64) int64 {
	TransformInfoRequestHelperFactory__clinit()
	TransformInfoRequestHelperFactory__sv_CLASSNAME = v
	return v
	return 0
}
var TransformInfoRequestHelperFactory__sv_FACTORYNAME int64 = 0
func TransformInfoRequestHelperFactory__sget_FACTORYNAME() int64 {
	TransformInfoRequestHelperFactory__clinit()
	return TransformInfoRequestHelperFactory__sv_FACTORYNAME
	return 0
}
func TransformInfoRequestHelperFactory__sset_FACTORYNAME(v int64) int64 {
	TransformInfoRequestHelperFactory__clinit()
	TransformInfoRequestHelperFactory__sv_FACTORYNAME = v
	return v
	return 0
}
func TransformInfoRequestHelperFactory__clinit() int64 {
	if (TransformInfoRequestHelperFactory__sinit != 0) {
		return 0
	}
	TransformInfoRequestHelperFactory__sinit = 1
	Object__clinit()
	TransformInfoRequestHelperFactory__sv_CLASSNAME = jr_literal(&jls_64dead155216, "taghelpers.transform.info.TransformInfoRequestHelper")
	TransformInfoRequestHelperFactory__sv_FACTORYNAME = jr_literal(&jls_8818627865e7, "TransformInfoRequestHelperFactory")
	return 0
	return 0
}
func TransformInfoRequestHelperFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func TransformInfoRequestHelperFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	TransformInfoRequestHelperFactory__initFields(this)
	return 0
	return 0
}
func TransformInfoRequestHelperFactory__new_0() int64 {
	TransformInfoRequestHelperFactory__clinit()
	var this int64 = jnew(jcid_TransformInfoRequestHelperFactory, jsize_TransformInfoRequestHelperFactory)
	_ = this
	TransformInfoRequestHelperFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TransformInfoRequestHelperFactory__m_getInstance_2__pOO(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	return HelperFactory__s_getInstance_4__hSSOO(TransformInfoRequestHelperFactory__uget_FACTORYNAME(this), TransformInfoRequestHelperFactory__uget_CLASSNAME(this), l_hashMap, l_pageContext)
	return 0
	return 0
}
var jls_64dead155216 int64 = 0
var jls_8818627865e7 int64 = 0

