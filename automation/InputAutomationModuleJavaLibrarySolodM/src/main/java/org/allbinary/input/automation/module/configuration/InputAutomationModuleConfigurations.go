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
// jpackage org.allbinary.input.automation.module.configuration
// jclass InputAutomationModuleConfigurations extends Object
// jfield InputAutomationModuleConfigurations logUtil hashMap
var InputAutomationModuleConfigurations__sinit int64 = 0
func InputAutomationModuleConfigurations__clinit() int64 {
	if (InputAutomationModuleConfigurations__sinit != 0) {
		return 0
	}
	InputAutomationModuleConfigurations__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func InputAutomationModuleConfigurations__initFields(this int64) int64 {
	InputAutomationModuleConfigurations__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InputAutomationModuleConfigurations__init_2(this int64, p_abeClientInformation int64, p_file int64) int64 {
	var l_abeClientInformation int64 = p_abeClientInformation
	_ = l_abeClientInformation
	var l_file int64 = p_file
	_ = l_file
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	InputAutomationModuleConfigurations__initFields(this)
	jm_setHashMap_1__hO(this, HashMap__new_0())
	if (jexc != 0) {
		return 0
	}
	var l_bytes int64 = jr_newArray(100000)
	_ = l_bytes
	if (jexc != 0) {
		return 0
	}
	var l_idFile int64 = FileInputStream__new_1(l_file)
	_ = l_idFile
	if (jexc != 0) {
		return 0
	}
	var l_length int64 = jm_read_1__hA(l_idFile, l_bytes)
	_ = l_length
	if (jexc != 0) {
		return 0
	}
	var l_data int64 = jr_newString1(l_bytes)
	_ = l_data
	if (jexc != 0) {
		return 0
	}
	var l_endIndex int64 = String__m_lastIndexOfChar_1(l_data, 62)
	_ = l_endIndex
	if (jexc != 0) {
		return 0
	}
	var l_document int64 = DomDocumentHelper__s_create_1__hS(jm_substring_2__hII(l_data, 0, ji((l_endIndex + 1))))
	_ = l_document
	if (jexc != 0) {
		return 0
	}
	var l_nodeList int64 = jm_getElementsByTagName_1__hS(l_document, NewInputAutomationModulesData__sget_NAME())
	_ = l_nodeList
	if (jexc != 0) {
		return 0
	}
	if jt(jb((jm_getLength_0(l_nodeList) > 0))) {
		var l_nameNodeList int64 = jm_getElementsByTagName_1__hS(l_document, InputAutomationModuleData__sget_NAME())
		_ = l_nameNodeList
		if (jexc != 0) {
			return 0
		}
		jm_putF_3__hSOS(InputAutomationModuleConfigurations__uget_logUtil(this), jr_concat(jr_literal(&jls_0d317d5c43d9, "Number Of Module(s) Specified: "), jr_strOf(jm_getLength_0(l_nameNodeList))), this, jr_literal(&jls_18fbfd60a5a5, "Contructor"))
		if (jexc != 0) {
			return 0
		}
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N78286 bool = true
			_ = jfirst_N78286
			for {
				if (!jfirst_N78286) {
					l_index = ji((l_index + 1))
				}
				jfirst_N78286 = false
				if (!jt(jb((l_index < jm_getLength_0(l_nameNodeList))))) {
					break
				}
				var l_node int64 = jm_item_1__hI(l_nameNodeList, l_index)
				_ = l_node
				if (jexc != 0) {
					break
				}
				jm_add_1__hO(this, InputAutomationModuleConfiguration__new_2(l_abeClientInformation, l_node))
				if (jexc != 0) {
					break
				}
			}
		}
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func InputAutomationModuleConfigurations__new_2(p_abeClientInformation int64, p_file int64) int64 {
	InputAutomationModuleConfigurations__clinit()
	var this int64 = jnew(jcid_InputAutomationModuleConfigurations, jsize_InputAutomationModuleConfigurations)
	_ = this
	InputAutomationModuleConfigurations__init_2(this, p_abeClientInformation, p_file)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func InputAutomationModuleConfigurations__init_b_2(this int64, p_abeClientInformation int64, p_document int64) int64 {
	var l_abeClientInformation int64 = p_abeClientInformation
	_ = l_abeClientInformation
	var l_document int64 = p_document
	_ = l_document
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	InputAutomationModuleConfigurations__initFields(this)
	jm_setHashMap_1__hO(this, HashMap__new_0())
	if (jexc != 0) {
		return 0
	}
	var l_nameNodeList int64 = jm_getElementsByTagName_1__hS(l_document, InputAutomationModuleData__sget_NAME())
	_ = l_nameNodeList
	if (jexc != 0) {
		return 0
	}
	jm_putF_3__hSOS(InputAutomationModuleConfigurations__uget_logUtil(this), jr_concat(jr_literal(&jls_0d317d5c43d9, "Number Of Module(s) Specified: "), jr_strOf(jm_getLength_0(l_nameNodeList))), this, jr_literal(&jls_18fbfd60a5a5, "Contructor"))
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N78722 bool = true
		_ = jfirst_N78722
		for {
			if (!jfirst_N78722) {
				l_index = ji((l_index + 1))
			}
			jfirst_N78722 = false
			if (!jt(jb((l_index < jm_getLength_0(l_nameNodeList))))) {
				break
			}
			var l_node int64 = jm_item_1__hI(l_nameNodeList, l_index)
			_ = l_node
			if (jexc != 0) {
				break
			}
			jm_add_1__hO(this, InputAutomationModuleConfiguration__new_2(l_abeClientInformation, l_node))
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
func InputAutomationModuleConfigurations__new_b_2(p_abeClientInformation int64, p_document int64) int64 {
	InputAutomationModuleConfigurations__clinit()
	var this int64 = jnew(jcid_InputAutomationModuleConfigurations, jsize_InputAutomationModuleConfigurations)
	_ = this
	InputAutomationModuleConfigurations__init_b_2(this, p_abeClientInformation, p_document)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func InputAutomationModuleConfigurations__init_1(this int64, p_inputAutomationModuleConfigurationList int64) int64 {
	var l_inputAutomationModuleConfigurationList int64 = p_inputAutomationModuleConfigurationList
	_ = l_inputAutomationModuleConfigurationList
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	InputAutomationModuleConfigurations__initFields(this)
	jm_setHashMap_1__hO(this, HashMap__new_0())
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_inputAutomationModuleConfigurationList)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	var l_inputAutomationModuleConfiguration int64 = 0
	_ = l_inputAutomationModuleConfiguration
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N79094 bool = true
		_ = jfirst_N79094
		for {
			if (!jfirst_N79094) {
				l_index = ji((l_index + 1))
			}
			jfirst_N79094 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			l_inputAutomationModuleConfiguration = jm_get_1__hI(l_inputAutomationModuleConfigurationList, l_index)
			if (jexc != 0) {
				break
			}
			jm_add_1__hO(this, l_inputAutomationModuleConfiguration)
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
func InputAutomationModuleConfigurations__new_1(p_inputAutomationModuleConfigurationList int64) int64 {
	InputAutomationModuleConfigurations__clinit()
	var this int64 = jnew(jcid_InputAutomationModuleConfigurations, jsize_InputAutomationModuleConfigurations)
	_ = this
	InputAutomationModuleConfigurations__init_1(this, p_inputAutomationModuleConfigurationList)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func InputAutomationModuleConfigurations__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	InputAutomationModuleConfigurations__initFields(this)
	jm_setHashMap_1__hO(this, HashMap__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InputAutomationModuleConfigurations__new_0() int64 {
	InputAutomationModuleConfigurations__clinit()
	var this int64 = jnew(jcid_InputAutomationModuleConfigurations, jsize_InputAutomationModuleConfigurations)
	_ = this
	InputAutomationModuleConfigurations__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func InputAutomationModuleConfigurations__m_add_1__pO(this int64, p_inputAutomationModuleConfiguration int64) int64 {
	var l_inputAutomationModuleConfiguration int64 = p_inputAutomationModuleConfiguration
	_ = l_inputAutomationModuleConfiguration
	jm_put_2__hSO(jm_getHashMap_0(this), jm_getClassName_0(l_inputAutomationModuleConfiguration), l_inputAutomationModuleConfiguration)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InputAutomationModuleConfigurations__m_remove_1__pO(this int64, p_inputAutomationModuleConfiguration int64) int64 {
	var l_inputAutomationModuleConfiguration int64 = p_inputAutomationModuleConfiguration
	_ = l_inputAutomationModuleConfiguration
	jm_remove_1__hS(jm_getHashMap_0(this), jm_getClassName_0(l_inputAutomationModuleConfiguration))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InputAutomationModuleConfigurations__m_getHashMap_0(this int64) int64 {
	return InputAutomationModuleConfigurations__uget_hashMap(this)
	return 0
	return 0
}
func InputAutomationModuleConfigurations__m_setHashMap_1__pO(this int64, p_hashMap int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	InputAutomationModuleConfigurations__uset_hashMap(this, l_hashMap)
	return 0
	return 0
}
var jls_0d317d5c43d9 int64 = 0
var jls_18fbfd60a5a5 int64 = 0

