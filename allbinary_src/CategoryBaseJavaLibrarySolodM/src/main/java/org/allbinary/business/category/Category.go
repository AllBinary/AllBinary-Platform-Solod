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
// jclass Category extends Object implements CategoryInterface
// jfield Category logUtil commonStrings categoryHierarchyInterface categoryPropertiesInterface childCategoryVector typeVector PROPERTIES CATEGORY
var Category__sinit int64 = 0
var Category__sv_NOT_ROOT int64 = 0
func Category__sget_NOT_ROOT() int64 {
	Category__clinit()
	return Category__sv_NOT_ROOT
	return 0
}
func Category__sset_NOT_ROOT(v int64) int64 {
	Category__clinit()
	Category__sv_NOT_ROOT = v
	return v
	return 0
}
func Category__clinit() int64 {
	if (Category__sinit != 0) {
		return 0
	}
	Category__sinit = 1
	Object__clinit()
	Category__sv_NOT_ROOT = jr_literal(&jls_f1ecca97dda5, "This is not the root so it has no file path.")
	return 0
	return 0
}
func Category__initFields(this int64) int64 {
	Category__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	Category__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	Category__uset_childCategoryVector(this, BasicArrayListD__new_0())
	if (jexc != 0) {
		return 0
	}
	Category__uset_typeVector(this, BasicArrayListD__new_0())
	if (jexc != 0) {
		return 0
	}
	Category__uset_PROPERTIES(this, Integer__new_1(1))
	if (jexc != 0) {
		return 0
	}
	Category__uset_CATEGORY(this, Integer__new_1(0))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func Category__init_1(this int64, p_categoryPropertiesFactoryInterface int64) int64 {
	var l_categoryPropertiesFactoryInterface int64 = p_categoryPropertiesFactoryInterface
	_ = l_categoryPropertiesFactoryInterface
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	Category__initFields(this)
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_CATEGORY(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(Category__uget_logUtil(this), jgetf_CONSTRUCTOR(Category__uget_commonStrings(this)), this, jr_literal(&jls_5d0b36793db2, "Category(CategoryPropertiesFactoryInterface)"))
		if (jexc != 0) {
			return 0
		}
	}
	Category__uset_categoryPropertiesInterface(this, jm_getInstance_0(l_categoryPropertiesFactoryInterface))
	if (jexc != 0) {
		return 0
	}
	Category__uset_categoryHierarchyInterface(this, CategoryHierarchy__new_2(this, this))
	if (jexc != 0) {
		return 0
	}
	jm_log_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func Category__new_1(p_categoryPropertiesFactoryInterface int64) int64 {
	Category__clinit()
	var this int64 = jnew(jcid_Category, jsize_Category)
	_ = this
	Category__init_1(this, p_categoryPropertiesFactoryInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func Category__init_2(this int64, p_categoryPropertiesFactoryInterface int64, p_level int64) int64 {
	var l_categoryPropertiesFactoryInterface int64 = p_categoryPropertiesFactoryInterface
	_ = l_categoryPropertiesFactoryInterface
	var l_level int64 = p_level
	_ = l_level
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	Category__initFields(this)
	Category__uset_categoryPropertiesInterface(this, jm_getInstance_0(l_categoryPropertiesFactoryInterface))
	if (jexc != 0) {
		return 0
	}
	Category__uset_categoryHierarchyInterface(this, CategoryHierarchy__new_3(this, this, l_level))
	if (jexc != 0) {
		return 0
	}
	jm_log_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func Category__new_2(p_categoryPropertiesFactoryInterface int64, p_level int64) int64 {
	Category__clinit()
	var this int64 = jnew(jcid_Category, jsize_Category)
	_ = this
	Category__init_2(this, p_categoryPropertiesFactoryInterface, p_level)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func Category__init_3(this int64, p_rootCategoryInterface int64, p_parentCategoryInterface int64, p_categoryPropertiesFactoryInterface int64) int64 {
	var l_rootCategoryInterface int64 = p_rootCategoryInterface
	_ = l_rootCategoryInterface
	var l_parentCategoryInterface int64 = p_parentCategoryInterface
	_ = l_parentCategoryInterface
	var l_categoryPropertiesFactoryInterface int64 = p_categoryPropertiesFactoryInterface
	_ = l_categoryPropertiesFactoryInterface
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	Category__initFields(this)
	Category__uset_categoryPropertiesInterface(this, jm_getInstance_0(l_categoryPropertiesFactoryInterface))
	if (jexc != 0) {
		return 0
	}
	Category__uset_categoryHierarchyInterface(this, CategoryHierarchy__new_2(l_rootCategoryInterface, l_parentCategoryInterface))
	if (jexc != 0) {
		return 0
	}
	jm_log_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func Category__new_3(p_rootCategoryInterface int64, p_parentCategoryInterface int64, p_categoryPropertiesFactoryInterface int64) int64 {
	Category__clinit()
	var this int64 = jnew(jcid_Category, jsize_Category)
	_ = this
	Category__init_3(this, p_rootCategoryInterface, p_parentCategoryInterface, p_categoryPropertiesFactoryInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func Category__m_getKey_0(this int64) int64 {
	return jm_getKey_0(Category__uget_categoryPropertiesInterface(this))
	return 0
	return 0
}
func Category__m_getRootFilePath_0(this int64) int64 {
	var l_rootAbPath int64 = AbPath__new_2(Category__uget_NOT_ROOT(this), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
	_ = l_rootAbPath
	if (jexc != 0) {
		return 0
	}
	var l_categoryInterface int64 = jm_getRoot_0(Category__uget_categoryHierarchyInterface(this))
	_ = l_categoryInterface
	if (jexc != 0) {
		return 0
	}
	if jt(jm_isRoot_0(jm_getProperties_0(l_categoryInterface))) {
		var l_rootCategoryPropertiesInterface int64 = jm_getProperties_0(l_categoryInterface)
		_ = l_rootCategoryPropertiesInterface
		if (jexc != 0) {
			return 0
		}
		l_rootAbPath = jm_getRootFilePath_0(l_rootCategoryPropertiesInterface)
		if (jexc != 0) {
			return 0
		}
	}
	return l_rootAbPath
	return 0
	return 0
}
func Category__m_getFilePath_0(this int64) int64 {
	return AbPath__new_2(jr_concat(jm_toString_0(jm_getRootFilePath_0(this)), jm_toString_0(jm_getPath_1__hO(jm_getProperties_0(this), jm_getHierarchy_0(this)))), jm_getFileName_0(jm_getProperties_0(this)))
	return 0
	return 0
}
func Category__m_getWebAppPath_0(this int64) int64 {
	var l_categoryInterface int64 = jm_getRoot_0(Category__uget_categoryHierarchyInterface(this))
	_ = l_categoryInterface
	if (jexc != 0) {
		return 0
	}
	return jm_getWebAppPath_0(jm_getProperties_0(l_categoryInterface))
	return 0
	return 0
}
func Category__m_getPath_0(this int64) int64 {
	return jm_getPath_1__hO(Category__uget_categoryPropertiesInterface(this), Category__uget_categoryHierarchyInterface(this))
	return 0
	return 0
}
func Category__m_addChildProperty_1__pO(this int64, p_categoryPropertiesInterface int64) int64 {
	var l_categoryPropertiesInterface int64 = p_categoryPropertiesInterface
	_ = l_categoryPropertiesInterface
	jm_add_1__hO(Category__uget_typeVector(this), Category__uget_PROPERTIES(this))
	if (jexc != 0) {
		return 0
	}
	return jm_add_1__hO(Category__uget_childCategoryVector(this), l_categoryPropertiesInterface)
	return 0
	return 0
}
func Category__m_addChild_1__pO(this int64, p_categoryInterface int64) int64 {
	var l_categoryInterface int64 = p_categoryInterface
	_ = l_categoryInterface
	jm_removeDuplicateChild_1__hO(this, l_categoryInterface)
	if (jexc != 0) {
		return 0
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_CATEGORY(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(Category__uget_logUtil(this), jr_literal(&jls_41d09310aed9, "adding"), this, jr_literal(&jls_eaf06408e5fd, "addChild"))
		if (jexc != 0) {
			return 0
		}
	}
	var l_childCategoryHierarchyInterface int64 = jm_getHierarchy_0(l_categoryInterface)
	_ = l_childCategoryHierarchyInterface
	if (jexc != 0) {
		return 0
	}
	jm_setParent_1__hO(l_childCategoryHierarchyInterface, this)
	if (jexc != 0) {
		return 0
	}
	jm_setRoot_1__hU(l_childCategoryHierarchyInterface, jm_getRoot_0(jm_getHierarchy_0(this)))
	if (jexc != 0) {
		return 0
	}
	jm_setHierarchy_1__hO(l_categoryInterface, l_childCategoryHierarchyInterface)
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(Category__uget_typeVector(this), Category__uget_CATEGORY(this))
	if (jexc != 0) {
		return 0
	}
	return jm_add_1__hO(Category__uget_childCategoryVector(this), l_categoryInterface)
	return 0
	return 0
}
func Category__m_getChildNodes_0(this int64) int64 {
	return Category__uget_childCategoryVector(this)
	return 0
	return 0
}
func Category__m_removeChild_1__pO(this int64, p_categoryInterface int64) int64 {
	var l_categoryInterface int64 = p_categoryInterface
	_ = l_categoryInterface
	var l_removalVector int64 = BasicArrayListD__new_0()
	_ = l_removalVector
	if (jexc != 0) {
		return 0
	}
	var l_bool_return int64 = 0
	_ = l_bool_return
	var l_size int64 = jm_size_0(Category__uget_childCategoryVector(this))
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N73825 bool = true
		_ = jfirst_N73825
		for {
			if (!jfirst_N73825) {
				l_index = ji((l_index + 1))
			}
			jfirst_N73825 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			if jt(jb((Category__uget_CATEGORY(this) == jm_get_1__hI(Category__uget_typeVector(this), l_index)))) {
				var l_anyType int64 = jm_get_1__hI(Category__uget_childCategoryVector(this), l_index)
				_ = l_anyType
				if (jexc != 0) {
					break
				}
				var l_currentCategoryInterface int64 = l_anyType
				_ = l_currentCategoryInterface
				if jt(jb((jm_compareTo_1__hS(jm_getValue_0(jm_getProperties_0(l_currentCategoryInterface)), jm_getValue_0(jm_getProperties_0(l_categoryInterface))) == 0))) {
					jm_add_1__hO(l_removalVector, l_currentCategoryInterface)
					if (jexc != 0) {
						break
					}
					l_bool_return = 1
				}
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	jm_removal_1__hO(this, l_removalVector)
	if (jexc != 0) {
		return 0
	}
	return l_bool_return
	return 0
	return 0
}
func Category__m_removal_1__pO(this int64, p_removalVector int64) int64 {
	var l_removalVector int64 = p_removalVector
	_ = l_removalVector
	var l_removalSize int64 = jm_size_0(l_removalVector)
	_ = l_removalSize
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N74329 bool = true
		_ = jfirst_N74329
		for {
			if (!jfirst_N74329) {
				l_index = ji((l_index + 1))
			}
			jfirst_N74329 = false
			if (!jt(jb((l_index < l_removalSize)))) {
				break
			}
			var l_anyType int64 = jm_get_1__hI(l_removalVector, l_index)
			_ = l_anyType
			if (jexc != 0) {
				break
			}
			var l_objectIndex int64 = jm_indexOf_1__hO(Category__uget_childCategoryVector(this), l_anyType)
			_ = l_objectIndex
			if (jexc != 0) {
				break
			}
			jm_removeAt_1(Category__uget_typeVector(this), l_objectIndex)
			if (jexc != 0) {
				break
			}
			jm_removeAt_1(Category__uget_childCategoryVector(this), l_objectIndex)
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
func Category__m_removeDuplicateChild_1__pO(this int64, p_categoryInterface int64) int64 {
	var l_categoryInterface int64 = p_categoryInterface
	_ = l_categoryInterface
	var l_removalVector int64 = BasicArrayListD__new_0()
	_ = l_removalVector
	if (jexc != 0) {
		return 0
	}
	var l_bool_return int64 = 0
	_ = l_bool_return
	var l_size int64 = jm_size_0(Category__uget_childCategoryVector(this))
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N74749 bool = true
		_ = jfirst_N74749
		for {
			if (!jfirst_N74749) {
				l_index = ji((l_index + 1))
			}
			jfirst_N74749 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_anyType int64 = jm_get_1__hI(Category__uget_childCategoryVector(this), l_index)
			_ = l_anyType
			if (jexc != 0) {
				break
			}
			if jt(jb((Category__uget_PROPERTIES(this) == jm_get_1__hI(Category__uget_typeVector(this), l_index)))) {
				var l_categoryPropertiesInterface int64 = l_anyType
				_ = l_categoryPropertiesInterface
				if jt(jb((jm_compareTo_1__hS(jm_getValue_0(jm_getProperties_0(l_categoryInterface)), jm_getValue_0(l_categoryPropertiesInterface)) == 0))) {
					jm_add_1__hO(l_removalVector, l_categoryPropertiesInterface)
					if (jexc != 0) {
						break
					}
					l_bool_return = 1
					break
				}
			} else if jt(jb((Category__uget_CATEGORY(this) == jm_get_1__hI(Category__uget_typeVector(this), l_index)))) {
				var l_existingCategoryInterface int64 = l_anyType
				_ = l_existingCategoryInterface
				var l_categoryPropertiesInterface int64 = jm_getProperties_0(l_existingCategoryInterface)
				_ = l_categoryPropertiesInterface
				if (jexc != 0) {
					break
				}
				if jt(jb((jm_compareTo_1__hS(jm_getValue_0(jm_getProperties_0(l_categoryInterface)), jm_getValue_0(l_categoryPropertiesInterface)) == 0))) {
					jm_add_1__hO(l_removalVector, l_existingCategoryInterface)
					if (jexc != 0) {
						break
					}
					l_bool_return = 1
					break
				}
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	jm_removal_1__hO(this, l_removalVector)
	if (jexc != 0) {
		return 0
	}
	return l_bool_return
	return 0
	return 0
}
func Category__m_isLeaf_0(this int64) int64 {
	if jt(jb((Category__uget_childCategoryVector(this) == 0))) {
		jthrow(Exception__new_1(jr_literal(&jls_6646c15d4eab, "Category Error")))
		if (jexc != 0) {
			return 0
		}
	}
	if jt(jb((jm_size_0(Category__uget_childCategoryVector(this)) == 0))) {
		return 1
	} else {
		return 0
	}
	return 0
	return 0
}
func Category__m_getProperties_0(this int64) int64 {
	return Category__uget_categoryPropertiesInterface(this)
	return 0
	return 0
}
func Category__m_setProperties_1__pO(this int64, p_categoryPropertiesInterface int64) int64 {
	var l_categoryPropertiesInterface int64 = p_categoryPropertiesInterface
	_ = l_categoryPropertiesInterface
	Category__uset_categoryPropertiesInterface(this, l_categoryPropertiesInterface)
	return 0
	return 0
}
func Category__m_getHierarchy_0(this int64) int64 {
	return Category__uget_categoryHierarchyInterface(this)
	return 0
	return 0
}
func Category__m_setHierarchy_1__pO(this int64, p_categoryHierarchyInterface int64) int64 {
	var l_categoryHierarchyInterface int64 = p_categoryHierarchyInterface
	_ = l_categoryHierarchyInterface
	Category__uset_categoryHierarchyInterface(this, l_categoryHierarchyInterface)
	return 0
	return 0
}
func Category__m_isValid_0(this int64) int64 {
	if jt(jnot(jm_booleanValue_0(jm_isValid_0(Category__uget_categoryPropertiesInterface(this))))) {
		return 0
	}
	var l_size int64 = jm_size_0(Category__uget_childCategoryVector(this))
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N75971 bool = true
		_ = jfirst_N75971
		for {
			if (!jfirst_N75971) {
				l_index = ji((l_index + 1))
			}
			jfirst_N75971 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_anyType int64 = jm_get_1__hI(Category__uget_childCategoryVector(this), l_index)
			_ = l_anyType
			if (jexc != 0) {
				break
			}
			if jt(jb((Category__uget_PROPERTIES(this) == jm_get_1__hI(Category__uget_typeVector(this), l_index)))) {
				var l_categoryPropertiesInterface int64 = l_anyType
				_ = l_categoryPropertiesInterface
				if jt(jnot(jm_booleanValue_0(jm_isValid_0(l_categoryPropertiesInterface)))) {
					return 0
				}
			} else if jt(jb((Category__uget_CATEGORY(this) == jm_get_1__hI(Category__uget_typeVector(this), l_index)))) {
				var l_categoryInterface int64 = l_anyType
				_ = l_categoryInterface
				if jt(jnot(jm_booleanValue_0(jm_isValid_0(l_categoryInterface)))) {
					return 0
				}
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 1
	return 0
	return 0
}
func Category__m_toValidationInfoDoc_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func Category__m_toValidationInfoNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	return 0
	return 0
	return 0
}
func Category__m_validationInfo_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func Category__m_toHashMap_0(this int64) int64 {
	var l_categoryHashMap int64 = jm_toHashMap_0(Category__uget_categoryPropertiesInterface(this))
	_ = l_categoryHashMap
	if (jexc != 0) {
		return 0
	}
	return l_categoryHashMap
	return 0
	return 0
}
func Category__m_toVector_0(this int64) int64 {
	var l_categoryVector int64 = jm_toVector_0(Category__uget_categoryPropertiesInterface(this))
	_ = l_categoryVector
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(l_categoryVector, Category__uget_childCategoryVector(this))
	if (jexc != 0) {
		return 0
	}
	return l_categoryVector
	return 0
	return 0
}
func Category__m_log_0(this int64) int64 {
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_CATEGORY(LogConfigTypeFactory__s_getInstance_0()))) {
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_9b267b93e682, "Category Name: "))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jm_getValue_0(Category__uget_categoryPropertiesInterface(this)))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_ad1c461de8d5, "\x0aPath = "))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jm_toString_0(jm_getPath_0(this)))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_914f80909ed4, "\x0aFile Path: "))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jm_toString_0(jm_getFilePath_0(this)))
		if (jexc != 0) {
			return 0
		}
		jm_putF_3__hSOS(Category__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_c486e4253da8, "log()"))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
var jls_f1ecca97dda5 int64 = 0
var jls_5d0b36793db2 int64 = 0
var jls_41d09310aed9 int64 = 0
var jls_eaf06408e5fd int64 = 0
var jls_6646c15d4eab int64 = 0
var jls_9b267b93e682 int64 = 0
var jls_ad1c461de8d5 int64 = 0
var jls_914f80909ed4 int64 = 0
var jls_c486e4253da8 int64 = 0

