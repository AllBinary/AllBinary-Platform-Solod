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
// jpackage org.allbinary.data.tables.transform.info
// jclass TransformInfoEntityFactory extends Object
var TransformInfoEntityFactory__sinit int64 = 0
func TransformInfoEntityFactory__clinit() int64 {
	if (TransformInfoEntityFactory__sinit != 0) {
		return 0
	}
	TransformInfoEntityFactory__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func TransformInfoEntityFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func TransformInfoEntityFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	TransformInfoEntityFactory__initFields(this)
	return 0
	return 0
}
func TransformInfoEntityFactory__new_0() int64 {
	TransformInfoEntityFactory__clinit()
	var this int64 = jnew(jcid_TransformInfoEntityFactory, jsize_TransformInfoEntityFactory)
	_ = this
	TransformInfoEntityFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TransformInfoEntityFactory__s_getInstance_3__pOOO(p_transformInfoObjectConfigGeneratorFactoryInterface int64, p_transformInfoObjectConfigAndManipulatorFactoryInterface int64, p_transformInfoFactoryInterface int64) int64 {
	TransformInfoEntityFactory__clinit()
	var l_transformInfoObjectConfigGeneratorFactoryInterface int64 = p_transformInfoObjectConfigGeneratorFactoryInterface
	_ = l_transformInfoObjectConfigGeneratorFactoryInterface
	var l_transformInfoObjectConfigAndManipulatorFactoryInterface int64 = p_transformInfoObjectConfigAndManipulatorFactoryInterface
	_ = l_transformInfoObjectConfigAndManipulatorFactoryInterface
	var l_transformInfoFactoryInterface int64 = p_transformInfoFactoryInterface
	_ = l_transformInfoFactoryInterface
	var l_logUtil int64 = LogUtil__s_getInstance_0()
	_ = l_logUtil
	if (jexc != 0) {
		return 0
	}
	for {
		return TransformInfoEntity__new_3(l_transformInfoObjectConfigGeneratorFactoryInterface, l_transformInfoObjectConfigAndManipulatorFactoryInterface, l_transformInfoFactoryInterface)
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
			jm_put_4__hSSSU(l_logUtil, jgetf_EXCEPTION(l_commonStrings), jr_literal(&jls_e9e5be33aabd, "TransformInfoEntityFactory"), jgetf_GET_INSTANCE(l_commonStrings), l_e)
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
var jls_e9e5be33aabd int64 = 0

