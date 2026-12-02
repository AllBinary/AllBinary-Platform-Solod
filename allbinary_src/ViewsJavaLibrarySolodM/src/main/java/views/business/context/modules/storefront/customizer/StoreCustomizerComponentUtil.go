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
// jpackage views.business.context.modules.storefront.customizer
// jclass StoreCustomizerComponentUtil extends Object
// jfield StoreCustomizerComponentUtil logUtil
var StoreCustomizerComponentUtil__sinit int64 = 0
var StoreCustomizerComponentUtil__sv_instance int64 = 0
func StoreCustomizerComponentUtil__sget_instance() int64 {
	StoreCustomizerComponentUtil__clinit()
	return StoreCustomizerComponentUtil__sv_instance
	return 0
}
func StoreCustomizerComponentUtil__sset_instance(v int64) int64 {
	StoreCustomizerComponentUtil__clinit()
	StoreCustomizerComponentUtil__sv_instance = v
	return v
	return 0
}
func StoreCustomizerComponentUtil__clinit() int64 {
	if (StoreCustomizerComponentUtil__sinit != 0) {
		return 0
	}
	StoreCustomizerComponentUtil__sinit = 1
	Object__clinit()
	StoreCustomizerComponentUtil__sv_instance = StoreCustomizerComponentUtil__new_0()
	return 0
	return 0
}
func StoreCustomizerComponentUtil__initFields(this int64) int64 {
	StoreCustomizerComponentUtil__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StoreCustomizerComponentUtil__s_getInstance_0() int64 {
	StoreCustomizerComponentUtil__clinit()
	return StoreCustomizerComponentUtil__sget_instance()
	return 0
	return 0
}
func StoreCustomizerComponentUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	StoreCustomizerComponentUtil__initFields(this)
	return 0
	return 0
}
func StoreCustomizerComponentUtil__new_0() int64 {
	StoreCustomizerComponentUtil__clinit()
	var this int64 = jnew(jcid_StoreCustomizerComponentUtil, jsize_StoreCustomizerComponentUtil)
	_ = this
	StoreCustomizerComponentUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func StoreCustomizerComponentUtil__m_generate_2__pOO(this int64, p_abeClientInformation int64, p_transformInfoInterface int64) int64 {
	var l_abeClientInformation int64 = p_abeClientInformation
	_ = l_abeClientInformation
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(StoreCustomizerComponentUtil__uget_logUtil(this), jr_concat(jr_literal(&jls_24b87c28ba5f, "Generating Modified Views For: "), jm_getName_0(l_transformInfoInterface)), this, jr_literal(&jls_0ee4c3c7beb3, "generateModifiedViews()"))
		if (jexc != 0) {
			return 0
		}
	}
	var l_customizerUtil int64 = CustomizerUtil__s_getInstance_0()
	_ = l_customizerUtil
	if (jexc != 0) {
		return 0
	}
	var l_allCustomizedViews int64 = jm_getTransformInfoObjectConfigGroupComponentNodes_1__hO(l_customizerUtil, l_transformInfoInterface)
	_ = l_allCustomizedViews
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_allCustomizedViews)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N70557 bool = true
		_ = jfirst_N70557
		for {
			if (!jfirst_N70557) {
				l_index = ji((l_index + 1))
			}
			jfirst_N70557 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_nextTransformInfoInterface int64 = jm_get_1__hI(l_allCustomizedViews, l_index)
			_ = l_nextTransformInfoInterface
			if (jexc != 0) {
				break
			}
			var l_allViewsToBeModified int64 = jm_getTransformInfoObjectConfigComponentNodesToCustomize_2__hOO(l_customizerUtil, l_transformInfoInterface, l_nextTransformInfoInterface)
			_ = l_allViewsToBeModified
			if (jexc != 0) {
				break
			}
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(StoreCustomizerComponentUtil__uget_logUtil(this), jr_concat(jr_literal(&jls_51e0fbf2649d, "View or component that was modified by a Customizer: "), jm_getName_0(l_nextTransformInfoInterface)), this, jr_literal(&jls_0ee4c3c7beb3, "generateModifiedViews()"))
				if (jexc != 0) {
					break
				}
			}
			jm_generate_3__hOOO(this, l_abeClientInformation, l_transformInfoInterface, l_allViewsToBeModified)
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())
	return 0
	return 0
}
func StoreCustomizerComponentUtil__m_generate_3__pOOO(this int64, p_abeClientInformation int64, p_transformInfoInterface int64, p_allViewsToBeModifiedVector int64) int64 {
	var l_abeClientInformation int64 = p_abeClientInformation
	_ = l_abeClientInformation
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	var l_allViewsToBeModifiedVector int64 = p_allViewsToBeModifiedVector
	_ = l_allViewsToBeModifiedVector
	var l_customizerUtil int64 = CustomizerUtil__s_getInstance_0()
	_ = l_customizerUtil
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_allViewsToBeModifiedVector)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N71134 bool = true
		_ = jfirst_N71134
		for {
			if (!jfirst_N71134) {
				l_index = ji((l_index + 1))
			}
			jfirst_N71134 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_nextTransformInfoInterface int64 = jm_get_1__hI(l_allViewsToBeModifiedVector, l_index)
			_ = l_nextTransformInfoInterface
			if (jexc != 0) {
				break
			}
			var l_specifiedTransformInfoInterface int64 = jm_getTransformInfoInterfaceToCustomize_2__hOO(l_customizerUtil, l_transformInfoInterface, l_nextTransformInfoInterface)
			_ = l_specifiedTransformInfoInterface
			if (jexc != 0) {
				break
			}
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(StoreCustomizerComponentUtil__uget_logUtil(this), jr_concat(jr_literal(&jls_03930fd8d6da, "Retrieved: "), jm_getName_0(l_specifiedTransformInfoInterface)), this, jr_literal(&jls_0ee4c3c7beb3, "generateModifiedViews()"))
				if (jexc != 0) {
					break
				}
			}
			jm_generate_3__hOOO(TransformGeneratorUtil__s_getInstance_0(), l_abeClientInformation, l_nextTransformInfoInterface, l_specifiedTransformInfoInterface)
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_24b87c28ba5f int64 = 0
var jls_0ee4c3c7beb3 int64 = 0
var jls_51e0fbf2649d int64 = 0
var jls_03930fd8d6da int64 = 0

