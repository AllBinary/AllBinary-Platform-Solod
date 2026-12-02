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
// jclass InputAutomationModuleConfiguration extends Object
// jfield InputAutomationModuleConfiguration logUtil commonStrings className name inputAutomationModuleInterface
var InputAutomationModuleConfiguration__sinit int64 = 0
func InputAutomationModuleConfiguration__clinit() int64 {
	if (InputAutomationModuleConfiguration__sinit != 0) {
		return 0
	}
	InputAutomationModuleConfiguration__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func InputAutomationModuleConfiguration__initFields(this int64) int64 {
	InputAutomationModuleConfiguration__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	InputAutomationModuleConfiguration__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InputAutomationModuleConfiguration__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	InputAutomationModuleConfiguration__initFields(this)
	return 0
	return 0
}
func InputAutomationModuleConfiguration__new_0() int64 {
	InputAutomationModuleConfiguration__clinit()
	var this int64 = jnew(jcid_InputAutomationModuleConfiguration, jsize_InputAutomationModuleConfiguration)
	_ = this
	InputAutomationModuleConfiguration__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func InputAutomationModuleConfiguration__init_2(this int64, p_abeClientInformation int64, p_node int64) int64 {
	var l_abeClientInformation int64 = p_abeClientInformation
	_ = l_abeClientInformation
	var l_node int64 = p_node
	_ = l_node
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	InputAutomationModuleConfiguration__initFields(this)
	jm_init_2__hOO(this, l_abeClientInformation, l_node)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InputAutomationModuleConfiguration__new_2(p_abeClientInformation int64, p_node int64) int64 {
	InputAutomationModuleConfiguration__clinit()
	var this int64 = jnew(jcid_InputAutomationModuleConfiguration, jsize_InputAutomationModuleConfiguration)
	_ = this
	InputAutomationModuleConfiguration__init_2(this, p_abeClientInformation, p_node)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func InputAutomationModuleConfiguration__init_3(this int64, p_abeClientInformation int64, p_name int64, p_className int64) int64 {
	var l_abeClientInformation int64 = p_abeClientInformation
	_ = l_abeClientInformation
	var l_name int64 = p_name
	_ = l_name
	var l_className int64 = p_className
	_ = l_className
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	InputAutomationModuleConfiguration__initFields(this)
	jm_setName_1__hS(this, l_name)
	if (jexc != 0) {
		return 0
	}
	jm_setClassName_1__hS(this, l_className)
	if (jexc != 0) {
		return 0
	}
	jm_init_1__hO(this, l_abeClientInformation)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InputAutomationModuleConfiguration__new_3(p_abeClientInformation int64, p_name int64, p_className int64) int64 {
	InputAutomationModuleConfiguration__clinit()
	var this int64 = jnew(jcid_InputAutomationModuleConfiguration, jsize_InputAutomationModuleConfiguration)
	_ = this
	InputAutomationModuleConfiguration__init_3(this, p_abeClientInformation, p_name, p_className)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func InputAutomationModuleConfiguration__init_1(this int64, p_inputAutomationModuleInterface int64) int64 {
	var l_inputAutomationModuleInterface int64 = p_inputAutomationModuleInterface
	_ = l_inputAutomationModuleInterface
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	InputAutomationModuleConfiguration__initFields(this)
	jm_setInputAutomationModuleInterface_1__hO(this, l_inputAutomationModuleInterface)
	if (jexc != 0) {
		return 0
	}
	jm_setClassName_1__hS(this, jr_classNameOf(InputAutomationModuleConfiguration__uget_inputAutomationModuleInterface(this)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InputAutomationModuleConfiguration__new_1(p_inputAutomationModuleInterface int64) int64 {
	InputAutomationModuleConfiguration__clinit()
	var this int64 = jnew(jcid_InputAutomationModuleConfiguration, jsize_InputAutomationModuleConfiguration)
	_ = this
	InputAutomationModuleConfiguration__init_1(this, p_inputAutomationModuleInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func InputAutomationModuleConfiguration__m_init_2__pOO(this int64, p_abeClientInformation int64, p_node int64) int64 {
	var l_abeClientInformation int64 = p_abeClientInformation
	_ = l_abeClientInformation
	var l_node int64 = p_node
	_ = l_node
	var l_nodeList int64 = jm_getChildNodes_0(l_node)
	_ = l_nodeList
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_nodeList != 0))) {
		var l_classNameNode int64 = DomSearchHelper__s_getNode_2__hSO(DynamicObjectData__sget_NAME(), l_nodeList)
		_ = l_classNameNode
		if (jexc != 0) {
			return 0
		}
		if jt(jb((l_classNameNode != 0))) {
			jm_setClassName_1__hS(this, DomNodeHelper__s_getTextNodeValue_1__hO(l_classNameNode))
			if (jexc != 0) {
				return 0
			}
			jm_init_1__hO(this, l_abeClientInformation)
			if (jexc != 0) {
				return 0
			}
		} else {
			jm_putF_3__hSOS(InputAutomationModuleConfiguration__uget_logUtil(this), jr_literal(&jls_70b84d3e28c9, "Class Node Null"), this, jgetf_INIT(InputAutomationModuleConfiguration__uget_commonStrings(this)))
			if (jexc != 0) {
				return 0
			}
		}
	} else {
		jm_putF_3__hSOS(InputAutomationModuleConfiguration__uget_logUtil(this), jr_concat(InputAutomationData__sget_NAME(), jr_literal(&jls_e056ea33fa17, " Node Has No Children")), this, jr_literal(&jls_18fbfd60a5a5, "Contructor"))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func InputAutomationModuleConfiguration__m_init_1__pO(this int64, p_abeClientInformation int64) int64 {
	var l_abeClientInformation int64 = p_abeClientInformation
	_ = l_abeClientInformation
	for {
		jm_putF_3__hSOS(InputAutomationModuleConfiguration__uget_logUtil(this), jr_concat(jr_literal(&jls_06c189f44fdc, "Name: "), InputAutomationModuleConfiguration__u_getName_0(this)), this, jgetf_INIT(InputAutomationModuleConfiguration__uget_commonStrings(this)))
		if (jexc != 0) {
			break
		}
		jm_putF_3__hSOS(InputAutomationModuleConfiguration__uget_logUtil(this), jr_concat(jr_literal(&jls_035356aad0c7, "ClassName: "), InputAutomationModuleConfiguration__uget_className(this)), this, jgetf_INIT(InputAutomationModuleConfiguration__uget_commonStrings(this)))
		if (jexc != 0) {
			break
		}
		jm_setInputAutomationModuleInterface_1__hO(this, jm_getInstance_2__hOO(jm_getInstance_0(AbeFactory__s_getInstance_0()), l_abeClientInformation, InputAutomationModuleConfiguration__u_getClassName_0(this)))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(InputAutomationModuleConfiguration__uget_logUtil(this), jgetf_EXCEPTION(InputAutomationModuleConfiguration__uget_commonStrings(this)), this, jgetf_INIT(InputAutomationModuleConfiguration__uget_commonStrings(this)), l_e)
		if (jexc != 0) {
			return 0
		}
		jthrow(RuntimeException__new_0())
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
func InputAutomationModuleConfiguration__m_toDomNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	var l_node int64 = jm_createElement_1__hS(l_document, InputAutomationModuleData__sget_NAME())
	_ = l_node
	if (jexc != 0) {
		return 0
	}
	var l_classNameNode int64 = ModDomHelper__s_createTextNode_3__hOSO(l_document, DynamicObjectData__sget_NAME(), jm_getClassName_0(this))
	_ = l_classNameNode
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hO(l_node, l_classNameNode)
	if (jexc != 0) {
		return 0
	}
	return l_node
	return 0
	return 0
}
func InputAutomationModuleConfiguration__m_getName_0(this int64) int64 {
	return InputAutomationModuleConfiguration__uget_name(this)
	return 0
	return 0
}
func InputAutomationModuleConfiguration__m_setName_1__pS(this int64, p_name int64) int64 {
	var l_name int64 = p_name
	_ = l_name
	jm_putF_3__hSOS(InputAutomationModuleConfiguration__uget_logUtil(this), jr_concat(jr_literal(&jls_06c189f44fdc, "Name: "), l_name), this, jr_literal(&jls_0985692136f2, "setName"))
	if (jexc != 0) {
		return 0
	}
	InputAutomationModuleConfiguration__uset_name(this, l_name)
	return 0
	return 0
}
func InputAutomationModuleConfiguration__m_getClassName_0(this int64) int64 {
	return InputAutomationModuleConfiguration__uget_className(this)
	return 0
	return 0
}
func InputAutomationModuleConfiguration__m_setClassName_1__pS(this int64, p_className int64) int64 {
	var l_className int64 = p_className
	_ = l_className
	jm_putF_3__hSOS(InputAutomationModuleConfiguration__uget_logUtil(this), jr_concat(jr_literal(&jls_e95d31136169, "ClassName : "), l_className), this, jr_literal(&jls_8651a8d47c0b, "setClassName"))
	if (jexc != 0) {
		return 0
	}
	InputAutomationModuleConfiguration__uset_className(this, l_className)
	return 0
	return 0
}
func InputAutomationModuleConfiguration__m_getInputAutomationModuleInterface_0(this int64) int64 {
	return InputAutomationModuleConfiguration__uget_inputAutomationModuleInterface(this)
	return 0
	return 0
}
func InputAutomationModuleConfiguration__m_setInputAutomationModuleInterface_1__pO(this int64, p_inputAutomationModuleInterface int64) int64 {
	var l_inputAutomationModuleInterface int64 = p_inputAutomationModuleInterface
	_ = l_inputAutomationModuleInterface
	jm_putF_3__hSOS(InputAutomationModuleConfiguration__uget_logUtil(this), jr_concat(jr_literal(&jls_230b5c40d5e7, "InputAutomationModuleFactoryInterface : "), jr_strOf(l_inputAutomationModuleInterface)), this, jr_literal(&jls_b49c25e531f0, "setInputAutomationModuleInterface"))
	if (jexc != 0) {
		return 0
	}
	InputAutomationModuleConfiguration__uset_inputAutomationModuleInterface(this, l_inputAutomationModuleInterface)
	jm_setName_1__hS(this, jm_getName_0(InputAutomationModuleConfiguration__uget_inputAutomationModuleInterface(this)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_70b84d3e28c9 int64 = 0
var jls_e056ea33fa17 int64 = 0
var jls_18fbfd60a5a5 int64 = 0
var jls_06c189f44fdc int64 = 0
var jls_035356aad0c7 int64 = 0
var jls_0985692136f2 int64 = 0
var jls_e95d31136169 int64 = 0
var jls_8651a8d47c0b int64 = 0
var jls_230b5c40d5e7 int64 = 0
var jls_b49c25e531f0 int64 = 0

