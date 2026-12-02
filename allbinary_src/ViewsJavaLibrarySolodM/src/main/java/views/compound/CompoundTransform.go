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
// jpackage views.compound
// jclass CompoundTransform extends AbTransformer
// jfield CompoundTransform logUtil abeClientInformation
var CompoundTransform__sinit int64 = 0
func CompoundTransform__clinit() int64 {
	if (CompoundTransform__sinit != 0) {
		return 0
	}
	CompoundTransform__sinit = 1
	AbTransformer__clinit()
	return 0
	return 0
}
func CompoundTransform__initFields(this int64) int64 {
	CompoundTransform__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	CompoundTransform__uset_abeClientInformation(this, ServiceClientInformationInterfaceFactory__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CompoundTransform__init_1(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	AbTransformer__init_1(this, l_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	CompoundTransform__initFields(this)
	jm_setURIResolver_1__hO(this, StoreUriResolver__new_2(jm_getTransformInfoInterface_0(this), jm_getURIResolver_0(this)))
	if (jexc != 0) {
		return 0
	}
	var l_objectConfig int64 = CompoundContextTransformInfoObjectConfig__new_3(CompoundTransform__uget_abeClientInformation(this), jm_getTransformInfoInterface_0(this), jm_toXmlDoc_0(jm_getObjectConfigInterface_0(jm_getTransformInfoInterface_0(this))))
	_ = l_objectConfig
	if (jexc != 0) {
		return 0
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(CompoundTransform__uget_logUtil(this), jr_concat(jr_literal(&jls_441b7b039d60, "\x0aObjectConfig: \x0a"), jm_toString_0(l_objectConfig)), this, jgetf_CONSTRUCTOR(CompoundTransform__uget_commonStrings(this)))
		if (jexc != 0) {
			return 0
		}
	}
	var l_templateInputStream int64 = jm_createInputStream_0(l_objectConfig)
	_ = l_templateInputStream
	if (jexc != 0) {
		return 0
	}
	jm_setInputStream_1__hO(this, l_templateInputStream)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CompoundTransform__new_1(p_transformInfoInterface int64) int64 {
	CompoundTransform__clinit()
	var this int64 = jnew(jcid_CompoundTransform, jsize_CompoundTransform)
	_ = this
	CompoundTransform__init_1(this, p_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_441b7b039d60 int64 = 0

