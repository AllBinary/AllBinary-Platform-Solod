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
// jpackage org.allbinary.logic.visual.transform.info.objectConfig
// jclass TransformInfoObjectConfigNoManipulationFactory extends Object
// jfield TransformInfoObjectConfigNoManipulationFactory logUtil
var TransformInfoObjectConfigNoManipulationFactory__sinit int64 = 0
var TransformInfoObjectConfigNoManipulationFactory__sv_instance int64 = 0
func TransformInfoObjectConfigNoManipulationFactory__sget_instance() int64 {
	TransformInfoObjectConfigNoManipulationFactory__clinit()
	return TransformInfoObjectConfigNoManipulationFactory__sv_instance
	return 0
}
func TransformInfoObjectConfigNoManipulationFactory__sset_instance(v int64) int64 {
	TransformInfoObjectConfigNoManipulationFactory__clinit()
	TransformInfoObjectConfigNoManipulationFactory__sv_instance = v
	return v
	return 0
}
func TransformInfoObjectConfigNoManipulationFactory__clinit() int64 {
	if (TransformInfoObjectConfigNoManipulationFactory__sinit != 0) {
		return 0
	}
	TransformInfoObjectConfigNoManipulationFactory__sinit = 1
	Object__clinit()
	TransformInfoObjectConfigNoManipulationFactory__sv_instance = TransformInfoObjectConfigNoManipulationFactory__new_0()
	return 0
	return 0
}
func TransformInfoObjectConfigNoManipulationFactory__initFields(this int64) int64 {
	TransformInfoObjectConfigNoManipulationFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TransformInfoObjectConfigNoManipulationFactory__s_getInstance_0() int64 {
	TransformInfoObjectConfigNoManipulationFactory__clinit()
	return TransformInfoObjectConfigNoManipulationFactory__sget_instance()
	return 0
	return 0
}
func TransformInfoObjectConfigNoManipulationFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	TransformInfoObjectConfigNoManipulationFactory__initFields(this)
	return 0
	return 0
}
func TransformInfoObjectConfigNoManipulationFactory__new_0() int64 {
	TransformInfoObjectConfigNoManipulationFactory__clinit()
	var this int64 = jnew(jcid_TransformInfoObjectConfigNoManipulationFactory, jsize_TransformInfoObjectConfigNoManipulationFactory)
	_ = this
	TransformInfoObjectConfigNoManipulationFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TransformInfoObjectConfigNoManipulationFactory__m_getInstance_2__pOO(this int64, p_transformInfoInterface int64, p_objectConfigFileAbPath int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	var l_objectConfigFileAbPath int64 = p_objectConfigFileAbPath
	_ = l_objectConfigFileAbPath
	for {
		var l_transformInfoObjectConfigData int64 = TransformInfoObjectConfigData__s_getInstance_0()
		_ = l_transformInfoObjectConfigData
		if (jexc != 0) {
			break
		}
		var l_data int64 = jm_get_1__hO(CryptFileReader__new_2(jgetf_UNCRYPTED_EXTENSION(l_transformInfoObjectConfigData), jgetf_ENCRYPTED_EXTENSION(jm_getInstance_0(l_transformInfoObjectConfigData))), l_objectConfigFileAbPath)
		_ = l_data
		if (jexc != 0) {
			break
		}
		return TransformInfoObjectConfig__new_2(l_transformInfoInterface, DomDocumentHelper__s_create_1__hS(l_data))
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
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEWERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(TransformInfoObjectConfigNoManipulationFactory__uget_logUtil(this), jr_literal(&jls_833dcb103e58, "Could Not Load Object Config"), this, jgetf_GET_INSTANCE(l_commonStrings), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		jthrow(l_e)
		if (jexc != 0) {
			return 0
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_833dcb103e58 int64 = 0

