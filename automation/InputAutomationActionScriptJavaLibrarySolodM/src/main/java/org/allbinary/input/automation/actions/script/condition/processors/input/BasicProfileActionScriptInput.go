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
// jpackage org.allbinary.input.automation.actions.script.condition.processors.input
// jclass BasicProfileActionScriptInput extends BasicProfileActionScriptProcessor implements ProfileActionScriptInputInterface
// jfield BasicProfileActionScriptInput logUtil inputRobotInterface time
var BasicProfileActionScriptInput__sinit int64 = 0
func BasicProfileActionScriptInput__clinit() int64 {
	if (BasicProfileActionScriptInput__sinit != 0) {
		return 0
	}
	BasicProfileActionScriptInput__sinit = 1
	BasicProfileActionScriptProcessor__clinit()
	return 0
	return 0
}
func BasicProfileActionScriptInput__initFields(this int64) int64 {
	BasicProfileActionScriptInput__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BasicProfileActionScriptInput__init_2(this int64, p_label int64, p_node int64) int64 {
	var l_label int64 = p_label
	_ = l_label
	var l_node int64 = p_node
	_ = l_node
	BasicProfileActionScriptProcessor__init_2(this, l_label, l_node)
	if (jexc != 0) {
		return 0
	}
	BasicProfileActionScriptInput__initFields(this)
	jm_putF_3__hSOS(BasicProfileActionScriptInput__uget_logUtil(this), jr_concat(jgetf_START(BasicProfileActionScriptInput__uget_commonStrings(this)), l_label), this, jgetf_CONSTRUCTOR(BasicProfileActionScriptInput__uget_commonStrings(this)))
	if (jexc != 0) {
		return 0
	}
	var l_actionNode int64 = DomSearchHelper__s_getNode_2__hSU(GenericProfileActionScriptInputData__sget_TYPE(), jm_getChildNodes_0(l_node))
	_ = l_actionNode
	if (jexc != 0) {
		return 0
	}
	var l_inputTypeString int64 = DomNodeHelper__s_getTextNodeValue_1__hO(l_actionNode)
	_ = l_inputTypeString
	if (jexc != 0) {
		return 0
	}
	var l_timeNode int64 = DomSearchHelper__s_getNodeNoThrow_2__hSU(GenericProfileActionScriptInputData__sget_DELAY(), jm_getChildNodes_0(l_node))
	_ = l_timeNode
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_timeNode != 0))) {
		var l_delayString int64 = DomNodeHelper__s_getTextNodeValue_1__hO(l_timeNode)
		_ = l_delayString
		if (jexc != 0) {
			return 0
		}
		jm_setTime_1__hI(this, jm_intValue_0(Integer__s_valueOfString_1(l_delayString)))
		if (jexc != 0) {
			return 0
		}
	} else {
		jm_setTime_1__hI(this, 0)
		if (jexc != 0) {
			return 0
		}
	}
	jm_setInputRobotInterface_1__hU(this, jm_get_1__hS(InputRobotFactory__s_getInstance_0(), l_inputTypeString))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BasicProfileActionScriptInput__new_2(p_label int64, p_node int64) int64 {
	BasicProfileActionScriptInput__clinit()
	var this int64 = jnew(jcid_BasicProfileActionScriptInput, jsize_BasicProfileActionScriptInput)
	_ = this
	BasicProfileActionScriptInput__init_2(this, p_label, p_node)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func BasicProfileActionScriptInput__init_1(this int64, p_label int64) int64 {
	var l_label int64 = p_label
	_ = l_label
	BasicProfileActionScriptProcessor__init_1(this, l_label)
	if (jexc != 0) {
		return 0
	}
	BasicProfileActionScriptInput__initFields(this)
	jm_putF_3__hSOS(BasicProfileActionScriptInput__uget_logUtil(this), jr_concat(jgetf_START(BasicProfileActionScriptInput__uget_commonStrings(this)), l_label), this, jgetf_CONSTRUCTOR(BasicProfileActionScriptInput__uget_commonStrings(this)))
	if (jexc != 0) {
		return 0
	}
	var l_inputRobotFactory int64 = InputRobotFactory__s_getInstance_0()
	_ = l_inputRobotFactory
	if (jexc != 0) {
		return 0
	}
	var l_hashtable int64 = jm_get_0(l_inputRobotFactory)
	_ = l_hashtable
	if (jexc != 0) {
		return 0
	}
	var l_set int64 = jm_keySet_0(l_hashtable)
	_ = l_set
	if (jexc != 0) {
		return 0
	}
	var l_iterator int64 = jm_iterator_0(l_set)
	_ = l_iterator
	if (jexc != 0) {
		return 0
	}
	jm_setInputRobotInterface_1__hU(this, jm_get_1__hO(l_inputRobotFactory, jm_next_0(l_iterator)))
	if (jexc != 0) {
		return 0
	}
	jm_setTime_1__hI(this, 0)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BasicProfileActionScriptInput__new_1(p_label int64) int64 {
	BasicProfileActionScriptInput__clinit()
	var this int64 = jnew(jcid_BasicProfileActionScriptInput, jsize_BasicProfileActionScriptInput)
	_ = this
	BasicProfileActionScriptInput__init_1(this, p_label)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func BasicProfileActionScriptInput__m_getTime_0(this int64) int64 {
	return BasicProfileActionScriptInput__uget_time(this)
	return 0
	return 0
}
func BasicProfileActionScriptInput__m_setTime_1__pI(this int64, p_time int64) int64 {
	var l_time int64 = p_time
	_ = l_time
	BasicProfileActionScriptInput__uset_time(this, l_time)
	return 0
	return 0
}
func BasicProfileActionScriptInput__m_BasicProfileActionScriptInput_toHashMap_0(this int64) int64 {
	var l_hashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, GenericProfileActionScriptInputData__sget_TYPE(), jm_getName_0(jm_getInputRobotInterface_0(this)))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, GenericProfileActionScriptInputData__sget_DELAY(), jr_strOfLong(jm_getTime_0(this)))
	if (jexc != 0) {
		return 0
	}
	jm_putF_3__hSOS(BasicProfileActionScriptInput__uget_logUtil(this), jr_concat(jr_literal(&jls_db1fb5379553, "HashMap: "), jm_toString_0(l_hashMap)), this, jr_literal(&jls_07ac7199ab67, "toHashMap()"))
	if (jexc != 0) {
		return 0
	}
	return l_hashMap
	return 0
	return 0
}
func BasicProfileActionScriptInput__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	var l_node int64 = ModDomHelper__s_createNodeWithValueNodes_3__hOSO(l_document, GenericProfileActionScriptInputData__sget_NAME(), jm_BasicProfileActionScriptInput_toHashMap_0(this))
	_ = l_node
	if (jexc != 0) {
		return 0
	}
	return l_node
	return 0
	return 0
}
func BasicProfileActionScriptInput__m_setInputRobotInterface_1__pO(this int64, p_inputRobotInterface int64) int64 {
	var l_inputRobotInterface int64 = p_inputRobotInterface
	_ = l_inputRobotInterface
	BasicProfileActionScriptInput__uset_inputRobotInterface(this, l_inputRobotInterface)
	return 0
	return 0
}
func BasicProfileActionScriptInput__m_getInputRobotInterface_0(this int64) int64 {
	return BasicProfileActionScriptInput__uget_inputRobotInterface(this)
	return 0
	return 0
}
func BasicProfileActionScriptInput__m_toString_0(this int64) int64 {
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, BasicProfileActionScriptProcessor__m_toString_0(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_530cd8d618fe, " Input Type: "))
	if (jexc != 0) {
		return 0
	}
	if jt(jb((jm_getInputRobotInterface_0(this) != 0))) {
		jm_append_1__hS(l_stringBuffer, jm_getName_0(jm_getInputRobotInterface_0(this)))
		if (jexc != 0) {
			return 0
		}
	} else {
		jm_append_1__hS(l_stringBuffer, jgetf_NULL_STRING(StringUtil__s_getInstance_0()))
		if (jexc != 0) {
			return 0
		}
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_5b9a79aa986c, " Time: "))
	if (jexc != 0) {
		return 0
	}
	jm_appendlong_1__hI(l_stringBuffer, jm_getTime_0(this))
	if (jexc != 0) {
		return 0
	}
	return jm_toString_0(l_stringBuffer)
	return 0
	return 0
}
var jls_db1fb5379553 int64 = 0
var jls_07ac7199ab67 int64 = 0
var jls_530cd8d618fe int64 = 0
var jls_5b9a79aa986c int64 = 0

