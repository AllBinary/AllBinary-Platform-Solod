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
// jpackage org.allbinary.business.category.properties
// jclass CategoryProperties extends Object implements CategoryPropertiesInterface
// jfield CategoryProperties logUtil category
var CategoryProperties__sinit int64 = 0
var CategoryProperties__sv_MAXDEPTH int64 = 0
func CategoryProperties__sget_MAXDEPTH() int64 {
	CategoryProperties__clinit()
	return CategoryProperties__sv_MAXDEPTH
	return 0
}
func CategoryProperties__sset_MAXDEPTH(v int64) int64 {
	CategoryProperties__clinit()
	CategoryProperties__sv_MAXDEPTH = v
	return v
	return 0
}
func CategoryProperties__clinit() int64 {
	if (CategoryProperties__sinit != 0) {
		return 0
	}
	CategoryProperties__sinit = 1
	Object__clinit()
	CategoryProperties__sv_MAXDEPTH = 100
	return 0
	return 0
}
func CategoryProperties__initFields(this int64) int64 {
	CategoryProperties__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CategoryProperties__init_1(this int64, p_name int64) int64 {
	var l_name int64 = p_name
	_ = l_name
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	CategoryProperties__initFields(this)
	CategoryProperties__uset_category(this, l_name)
	return 0
	return 0
}
func CategoryProperties__new_1(p_name int64) int64 {
	CategoryProperties__clinit()
	var this int64 = jnew(jcid_CategoryProperties, jsize_CategoryProperties)
	_ = this
	CategoryProperties__init_1(this, p_name)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func CategoryProperties__init_b_1(this int64, p_node int64) int64 {
	var l_node int64 = p_node
	_ = l_node
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	CategoryProperties__initFields(this)
	CategoryProperties__uset_category(this, CategoryUtil__s_getNameFromNode_1__hO(l_node))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CategoryProperties__new_b_1(p_node int64) int64 {
	CategoryProperties__clinit()
	var this int64 = jnew(jcid_CategoryProperties, jsize_CategoryProperties)
	_ = this
	CategoryProperties__init_b_1(this, p_node)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func CategoryProperties__init_c_1(this int64, p_categoryPropertiesHashMap int64) int64 {
	var l_categoryPropertiesHashMap int64 = p_categoryPropertiesHashMap
	_ = l_categoryPropertiesHashMap
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	CategoryProperties__initFields(this)
	CategoryProperties__uset_category(this, jr_newString1(jm_get_1__hS(l_categoryPropertiesHashMap, jgetf_NAME(CategoryData__s_getInstance_0()))))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CategoryProperties__new_c_1(p_categoryPropertiesHashMap int64) int64 {
	CategoryProperties__clinit()
	var this int64 = jnew(jcid_CategoryProperties, jsize_CategoryProperties)
	_ = this
	CategoryProperties__init_c_1(this, p_categoryPropertiesHashMap)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func CategoryProperties__m_isRealRoot_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func CategoryProperties__m_isRoot_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func CategoryProperties__m_getKey_0(this int64) int64 {
	return jm_getValue_0(this)
	return 0
	return 0
}
func CategoryProperties__m_getValue_0(this int64) int64 {
	return CategoryProperties__uget_category(this)
	return 0
	return 0
}
func CategoryProperties__m_getPath_1__pO(this int64, p_categoryHierarchyInterface int64) int64 {
	var l_categoryHierarchyInterface int64 = p_categoryHierarchyInterface
	_ = l_categoryHierarchyInterface
	var l_abPathData int64 = AbPathData__s_getInstance_0()
	_ = l_abPathData
	if (jexc != 0) {
		return 0
	}
	var l_pathStringBuffer int64 = StringMaker__new_0()
	_ = l_pathStringBuffer
	if (jexc != 0) {
		return 0
	}
	var l_list int64 = BasicArrayListD__new_0()
	_ = l_list
	if (jexc != 0) {
		return 0
	}
	var l_nextParentCategoryInterface int64 = jm_getParent_0(l_categoryHierarchyInterface)
	_ = l_nextParentCategoryInterface
	if (jexc != 0) {
		return 0
	}
	if jt(jb((this != jm_getProperties_0(l_nextParentCategoryInterface)))) {
		var l_depthIndex int64 = 0
		_ = l_depthIndex
		for jt(jb((l_nextParentCategoryInterface != 0))) {
			if jt(jm_isRealRoot_0(jm_getProperties_0(l_nextParentCategoryInterface))) {
				break
			}
			if jt(jm_isRoot_0(jm_getProperties_0(l_nextParentCategoryInterface))) {
				jm_addAt_2__hIS(l_list, 0, jm_toString_0(jm_getPath_0(l_nextParentCategoryInterface)))
				if (jexc != 0) {
					break
				}
			} else {
				jm_delete_2__hII(l_pathStringBuffer, 0, jm_length_0(l_pathStringBuffer))
				if (jexc != 0) {
					break
				}
				jm_addAt_2__hIS(l_list, 0, jm_toString_0(jm_append_1__hU(jm_append_1__hS(l_pathStringBuffer, jgetf_SEPARATOR(l_abPathData)), jm_getValue_0(jm_getProperties_0(l_nextParentCategoryInterface)))))
				if (jexc != 0) {
					break
				}
			}
			if jt(jb((l_nextParentCategoryInterface == jm_getParent_0(jm_getHierarchy_0(l_nextParentCategoryInterface))))) {
				break
			}
			l_nextParentCategoryInterface = jm_getParent_0(jm_getHierarchy_0(l_nextParentCategoryInterface))
			if (jexc != 0) {
				break
			}
			l_depthIndex = ji((l_depthIndex + 1))
			if jt(jb((l_depthIndex > CategoryProperties__sget_MAXDEPTH()))) {
				jthrow(Exception__new_1(jr_literal(&jls_55f6c13f943d, "Probably Major Error")))
				if (jexc != 0) {
					break
				}
			}
		}
		if (jexc != 0) {
			return 0
		}
	}
	jm_delete_2__hII(l_pathStringBuffer, 0, jm_length_0(l_pathStringBuffer))
	if (jexc != 0) {
		return 0
	}
	jm_append_1(jm_append_1__hS(l_pathStringBuffer, jgetf_SEPARATOR(l_abPathData)), jr_strOf(jm_getValue_0(this)))
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_list)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N72457 bool = true
		_ = jfirst_N72457
		for {
			if (!jfirst_N72457) {
				l_index = ji((l_index + 1))
			}
			jfirst_N72457 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			jm_append_1(l_pathStringBuffer, jr_strOf(jm_get_1__hI(l_list, l_index)))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_pathStringBuffer, jgetf_SEPARATOR(l_abPathData))
	if (jexc != 0) {
		return 0
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_CATEGORY(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(CategoryProperties__uget_logUtil(this), jr_concat(jr_literal(&jls_ceb467c6f874, "path = "), jm_toString_0(l_pathStringBuffer)), this, jr_literal(&jls_888f7b4c0b32, "getPath"))
		if (jexc != 0) {
			return 0
		}
	}
	return AbPath__new_2(jm_toString_0(l_pathStringBuffer), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
	return 0
	return 0
}
func CategoryProperties__m_getFileName_0(this int64) int64 {
	return jr_concat(jr_concat(jr_strOf(jm_getValue_0(this)), jgetf_EXTENSION_SEP(AbPathData__s_getInstance_0())), jgetf_UNCRYPTED_EXTENSION(CategoryData__s_getInstance_0()))
	return 0
	return 0
}
func CategoryProperties__m_getWebAppPath_0(this int64) int64 {
	jthrow(Exception__new_1(jr_literal(&jls_efc2ef9383bf, "Not Root")))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CategoryProperties__m_setValue_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	CategoryProperties__uset_category(this, l_value)
	return 0
	return 0
}
func CategoryProperties__m_isValid_0(this int64) int64 {
	var l_returnBoolean int64 = 0
	_ = l_returnBoolean
	if jt(jm_isValidRequired_3__hSII(StringValidationUtil__s_getInstance_0(), CategoryProperties__uget_category(this), 1, AbSqlData__sget_MAXSTRING())) {
		l_returnBoolean = 1
	}
	return l_returnBoolean
	return 0
	return 0
}
func CategoryProperties__m_toHashMap_0(this int64) int64 {
	var l_categoryHashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_categoryHashMap
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_categoryHashMap, jgetf_NAME(CategoryData__s_getInstance_0()), CategoryProperties__uget_category(this))
	if (jexc != 0) {
		return 0
	}
	return l_categoryHashMap
	return 0
	return 0
}
func CategoryProperties__m_toVector_0(this int64) int64 {
	var l_categoryVector int64 = BasicArrayListD__new_0()
	_ = l_categoryVector
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(l_categoryVector, CategoryProperties__uget_category(this))
	if (jexc != 0) {
		return 0
	}
	return l_categoryVector
	return 0
	return 0
}
func CategoryProperties__m_toValidationInfoDoc_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func CategoryProperties__m_toValidationInfoNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	return 0
	return 0
	return 0
}
func CategoryProperties__m_validationInfo_0(this int64) int64 {
	return 0
	return 0
	return 0
}
var jls_55f6c13f943d int64 = 0
var jls_ceb467c6f874 int64 = 0
var jls_888f7b4c0b32 int64 = 0
var jls_efc2ef9383bf int64 = 0

