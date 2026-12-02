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
// jpackage org.allbinary.business.category.store
// jclass StoreCategoryFactory extends CategoryAbstractFactory implements CategoryFactoryInterface
// jfield StoreCategoryFactory logUtil transformInfoInterface
var StoreCategoryFactory__sinit int64 = 0
func StoreCategoryFactory__clinit() int64 {
	if (StoreCategoryFactory__sinit != 0) {
		return 0
	}
	StoreCategoryFactory__sinit = 1
	CategoryAbstractFactory__clinit()
	return 0
	return 0
}
func StoreCategoryFactory__initFields(this int64) int64 {
	StoreCategoryFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StoreCategoryFactory__init_1(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	CategoryAbstractFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	StoreCategoryFactory__initFields(this)
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_CATEGORY(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(StoreCategoryFactory__uget_logUtil(this), jgetf_START(StoreCategoryFactory__uget_commonStrings(this)), this, jr_literal(&jls_2ee7ef5ebaf1, "StoreCategoryFactory(TransformInfoInterface transformInfoInterface)"))
		if (jexc != 0) {
			return 0
		}
	}
	StoreCategoryFactory__uset_transformInfoInterface(this, l_transformInfoInterface)
	return 0
	return 0
}
func StoreCategoryFactory__new_1(p_transformInfoInterface int64) int64 {
	StoreCategoryFactory__clinit()
	var this int64 = jnew(jcid_StoreCategoryFactory, jsize_StoreCategoryFactory)
	_ = this
	StoreCategoryFactory__init_1(this, p_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func StoreCategoryFactory__m_getRootInstance_0(this int64) int64 {
	for {
		var l_categoryPropertiesFactoryInterface int64 = RootStoreCategoryPropertiesFactory__new_1(StoreCategoryFactory__uget_transformInfoInterface(this))
		_ = l_categoryPropertiesFactoryInterface
		if (jexc != 0) {
			break
		}
		return Category__new_1(l_categoryPropertiesFactoryInterface)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_ENTITYFACTORYERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(StoreCategoryFactory__uget_logUtil(this), jgetf_EXCEPTION(StoreCategoryFactory__uget_commonStrings(this)), this, jr_literal(&jls_8b356de26bf7, "getInstance(String, int)"), l_e)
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
func StoreCategoryFactory__m_getRootInstance_1__pO(this int64, p_categoryPath int64) int64 {
	var l_categoryPath int64 = p_categoryPath
	_ = l_categoryPath
	for {
		var l_level int64 = CategoryUtil__s_getPathLevel_1__hO(l_categoryPath)
		_ = l_level
		if (jexc != 0) {
			break
		}
		var l_categoryPropertiesFactoryInterface int64 = RootStoreCategoryPropertiesFactory__new_2(StoreCategoryFactory__uget_transformInfoInterface(this), l_categoryPath)
		_ = l_categoryPropertiesFactoryInterface
		if (jexc != 0) {
			break
		}
		return Category__new_2(l_categoryPropertiesFactoryInterface, l_level)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_ENTITYFACTORYERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(StoreCategoryFactory__uget_logUtil(this), jgetf_EXCEPTION(StoreCategoryFactory__uget_commonStrings(this)), this, jr_literal(&jls_8b356de26bf7, "getInstance(String, int)"), l_e)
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
func StoreCategoryFactory__m_getRootInstanceFromNode_1__pO(this int64, p_node int64) int64 {
	var l_node int64 = p_node
	_ = l_node
	for {
		var l_categoryPropertiesFactoryInterface int64 = RootStoreCategoryPropertiesFactory__new_2(StoreCategoryFactory__uget_transformInfoInterface(this), l_node)
		_ = l_categoryPropertiesFactoryInterface
		if (jexc != 0) {
			break
		}
		var l_categoryPath int64 = AbPath__new_2(CategoryUtil__s_getNameFromNode_1__hO(l_node), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
		_ = l_categoryPath
		if (jexc != 0) {
			break
		}
		var l_level int64 = CategoryUtil__s_getPathLevel_1__hO(l_categoryPath)
		_ = l_level
		if (jexc != 0) {
			break
		}
		return Category__new_2(l_categoryPropertiesFactoryInterface, l_level)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_ENTITYFACTORYERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(StoreCategoryFactory__uget_logUtil(this), jgetf_EXCEPTION(StoreCategoryFactory__uget_commonStrings(this)), this, jr_literal(&jls_8b356de26bf7, "getInstance(String, int)"), l_e)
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
var jls_2ee7ef5ebaf1 int64 = 0
var jls_8b356de26bf7 int64 = 0

