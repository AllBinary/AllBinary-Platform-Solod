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
// jpackage org.allbinary.logic.visual.transform.generator
// jclass TransformsGeneratorUtil extends Object
// jfield TransformsGeneratorUtil logUtil
var TransformsGeneratorUtil__sinit int64 = 0
var TransformsGeneratorUtil__sv_instance int64 = 0
func TransformsGeneratorUtil__sget_instance() int64 {
	TransformsGeneratorUtil__clinit()
	return TransformsGeneratorUtil__sv_instance
	return 0
}
func TransformsGeneratorUtil__sset_instance(v int64) int64 {
	TransformsGeneratorUtil__clinit()
	TransformsGeneratorUtil__sv_instance = v
	return v
	return 0
}
func TransformsGeneratorUtil__clinit() int64 {
	if (TransformsGeneratorUtil__sinit != 0) {
		return 0
	}
	TransformsGeneratorUtil__sinit = 1
	Object__clinit()
	TransformsGeneratorUtil__sv_instance = TransformsGeneratorUtil__new_0()
	return 0
	return 0
}
func TransformsGeneratorUtil__initFields(this int64) int64 {
	TransformsGeneratorUtil__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TransformsGeneratorUtil__s_getInstance_0() int64 {
	TransformsGeneratorUtil__clinit()
	return TransformsGeneratorUtil__sget_instance()
	return 0
	return 0
}
func TransformsGeneratorUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	TransformsGeneratorUtil__initFields(this)
	return 0
	return 0
}
func TransformsGeneratorUtil__new_0() int64 {
	TransformsGeneratorUtil__clinit()
	var this int64 = jnew(jcid_TransformsGeneratorUtil, jsize_TransformsGeneratorUtil)
	_ = this
	TransformsGeneratorUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TransformsGeneratorUtil__m_generateComponentsFromObjectConfig_3__pOOS(this int64, p_abeClientInformation int64, p_transformInfoInterface int64, p_group int64) int64 {
	var l_abeClientInformation int64 = p_abeClientInformation
	_ = l_abeClientInformation
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	var l_group int64 = p_group
	_ = l_group
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(TransformsGeneratorUtil__uget_logUtil(this), jr_concat(jr_literal(&jls_6ed216fb9c93, "Started Group: "), l_group), this, jr_literal(&jls_73c619c65674, "generateComponentsFromObjectConfig(2)"))
		if (jexc != 0) {
			return 0
		}
	}
	var l_transformInfoObjectConfigInterface int64 = jm_getObjectConfigInterface_0(l_transformInfoInterface)
	_ = l_transformInfoObjectConfigInterface
	if (jexc != 0) {
		return 0
	}
	var l_result int64 = jm_generateComponentsFromObjectConfig_4__hOOOS(this, l_abeClientInformation, l_transformInfoObjectConfigInterface, l_transformInfoInterface, l_group)
	_ = l_result
	if (jexc != 0) {
		return 0
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(TransformsGeneratorUtil__uget_logUtil(this), jr_concat(jr_literal(&jls_57d92a0738c1, "End Group: "), l_group), this, jr_literal(&jls_73c619c65674, "generateComponentsFromObjectConfig(2)"))
		if (jexc != 0) {
			return 0
		}
	}
	return l_result
	return 0
	return 0
}
func TransformsGeneratorUtil__m_generateComponentsFromObjectConfig_4__pOOOS(this int64, p_abeClientInformation int64, p_transformInfoObjectConfigInterface int64, p_transformInfoInterface int64, p_group int64) int64 {
	var l_abeClientInformation int64 = p_abeClientInformation
	_ = l_abeClientInformation
	var l_transformInfoObjectConfigInterface int64 = p_transformInfoObjectConfigInterface
	_ = l_transformInfoObjectConfigInterface
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	var l_group int64 = p_group
	_ = l_group
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(TransformsGeneratorUtil__uget_logUtil(this), jr_concat(jr_literal(&jls_6ed216fb9c93, "Started Group: "), l_group), this, jr_literal(&jls_480f5cc20a1f, "generateComponentsFromObjectConfig()"))
		if (jexc != 0) {
			return 0
		}
	}
	var l_transformInfoObjectConfigComponentVector int64 = jm_getTransformsGroup_1__hS(l_transformInfoObjectConfigInterface, l_group)
	_ = l_transformInfoObjectConfigComponentVector
	if (jexc != 0) {
		return 0
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_e41f139a34e8, "Processing "))
		if (jexc != 0) {
			return 0
		}
		jm_appendint_1__hI(l_stringBuffer, jm_size_0(l_transformInfoObjectConfigComponentVector))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_b12c45c4d70f, " Components Group: "))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, l_group)
		if (jexc != 0) {
			return 0
		}
		jm_putF_3__hSOS(TransformsGeneratorUtil__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_480f5cc20a1f, "generateComponentsFromObjectConfig()"))
		if (jexc != 0) {
			return 0
		}
	}
	if jt(jb((jm_size_0(l_transformInfoObjectConfigComponentVector) < 1))) {
		jthrow(Exception__new_1(jr_literal(&jls_49213cecf6c9, "No Pages Generated For Template.")))
		if (jexc != 0) {
			return 0
		}
	}
	var l_size int64 = jm_size_0(l_transformInfoObjectConfigComponentVector)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N70642 bool = true
		_ = jfirst_N70642
		for {
			if (!jfirst_N70642) {
				l_index = ji((l_index + 1))
			}
			jfirst_N70642 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_transformInfoObjectConfigComponent int64 = jm_get_1__hI(l_transformInfoObjectConfigComponentVector, l_index)
			_ = l_transformInfoObjectConfigComponent
			if (jexc != 0) {
				break
			}
			jm_generate_3__hOOO(TransformGeneratorUtil__s_getInstance_0(), l_abeClientInformation, l_transformInfoObjectConfigComponent, l_transformInfoInterface)
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(TransformsGeneratorUtil__uget_logUtil(this), jr_concat(jr_literal(&jls_d4238a291a10, "Done Group: "), l_group), this, jr_literal(&jls_480f5cc20a1f, "generateComponentsFromObjectConfig()"))
		if (jexc != 0) {
			return 0
		}
	}
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_c63e5d971c7d, "<!-- Generated all template views successfully for View: "))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_getName_0(l_transformInfoInterface))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_0a88c352d731, "-->"))
	if (jexc != 0) {
		return 0
	}
	return jm_toString_0(l_stringBuffer)
	return 0
	return 0
}
var jls_6ed216fb9c93 int64 = 0
var jls_73c619c65674 int64 = 0
var jls_57d92a0738c1 int64 = 0
var jls_480f5cc20a1f int64 = 0
var jls_e41f139a34e8 int64 = 0
var jls_b12c45c4d70f int64 = 0
var jls_49213cecf6c9 int64 = 0
var jls_d4238a291a10 int64 = 0
var jls_c63e5d971c7d int64 = 0
var jls_0a88c352d731 int64 = 0

