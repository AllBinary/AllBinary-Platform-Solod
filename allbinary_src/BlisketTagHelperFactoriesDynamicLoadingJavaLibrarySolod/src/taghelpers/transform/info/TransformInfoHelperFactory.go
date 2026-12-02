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
// jclass TransformInfoHelperFactory extends Object implements TagHelperFactoryInterface
var TransformInfoHelperFactory__sinit int64 = 0
var TransformInfoHelperFactory__sv_CLASSNAME int64 = 0
func TransformInfoHelperFactory__sget_CLASSNAME() int64 {
	TransformInfoHelperFactory__clinit()
	return TransformInfoHelperFactory__sv_CLASSNAME
	return 0
}
func TransformInfoHelperFactory__sset_CLASSNAME(v int64) int64 {
	TransformInfoHelperFactory__clinit()
	TransformInfoHelperFactory__sv_CLASSNAME = v
	return v
	return 0
}
var TransformInfoHelperFactory__sv_FACTORYNAME int64 = 0
func TransformInfoHelperFactory__sget_FACTORYNAME() int64 {
	TransformInfoHelperFactory__clinit()
	return TransformInfoHelperFactory__sv_FACTORYNAME
	return 0
}
func TransformInfoHelperFactory__sset_FACTORYNAME(v int64) int64 {
	TransformInfoHelperFactory__clinit()
	TransformInfoHelperFactory__sv_FACTORYNAME = v
	return v
	return 0
}
func TransformInfoHelperFactory__clinit() int64 {
	if (TransformInfoHelperFactory__sinit != 0) {
		return 0
	}
	TransformInfoHelperFactory__sinit = 1
	Object__clinit()
	TransformInfoHelperFactory__sv_CLASSNAME = jr_literal(&jls_69f3bac8c66d, "taghelpers.transform.info.TransformInfoHelper")
	TransformInfoHelperFactory__sv_FACTORYNAME = jr_literal(&jls_a9bf8be03856, "TransformInfoHelperFactory")
	return 0
	return 0
}
func TransformInfoHelperFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func TransformInfoHelperFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	TransformInfoHelperFactory__initFields(this)
	return 0
	return 0
}
func TransformInfoHelperFactory__new_0() int64 {
	TransformInfoHelperFactory__clinit()
	var this int64 = jnew(jcid_TransformInfoHelperFactory, jsize_TransformInfoHelperFactory)
	_ = this
	TransformInfoHelperFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TransformInfoHelperFactory__m_getInstance_2__pOO(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	return HelperFactory__s_getInstance_4__hSSOO(TransformInfoHelperFactory__uget_FACTORYNAME(this), TransformInfoHelperFactory__uget_CLASSNAME(this), l_hashMap, l_pageContext)
	return 0
	return 0
}
var jls_69f3bac8c66d int64 = 0
var jls_a9bf8be03856 int64 = 0

