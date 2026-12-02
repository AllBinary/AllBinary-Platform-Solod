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
// jpackage org.allbinary.input.automation.actions.script.condition
// jclass TimeIntervalActionScriptCondition extends BasicProfileActionScriptCondition implements TimeIntervalActionScriptConditionInterface
// jfield TimeIntervalActionScriptCondition logUtil timeIntervalActionScriptConditionJPanel timeHelper
var TimeIntervalActionScriptCondition__sinit int64 = 0
var TimeIntervalActionScriptCondition__sv_NAME int64 = 0
func TimeIntervalActionScriptCondition__sget_NAME() int64 {
	TimeIntervalActionScriptCondition__clinit()
	return TimeIntervalActionScriptCondition__sv_NAME
	return 0
}
func TimeIntervalActionScriptCondition__sset_NAME(v int64) int64 {
	TimeIntervalActionScriptCondition__clinit()
	TimeIntervalActionScriptCondition__sv_NAME = v
	return v
	return 0
}
func TimeIntervalActionScriptCondition__clinit() int64 {
	if (TimeIntervalActionScriptCondition__sinit != 0) {
		return 0
	}
	TimeIntervalActionScriptCondition__sinit = 1
	BasicProfileActionScriptCondition__clinit()
	TimeIntervalActionScriptCondition__sv_NAME = jr_literal(&jls_ce1d80b75344, "Time Interval")
	return 0
	return 0
}
func TimeIntervalActionScriptCondition__initFields(this int64) int64 {
	TimeIntervalActionScriptCondition__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TimeIntervalActionScriptCondition__init_1(this int64, p_node int64) int64 {
	var l_node int64 = p_node
	_ = l_node
	BasicProfileActionScriptCondition__init_2(this, TimeIntervalActionScriptCondition__sget_NAME(), l_node)
	if (jexc != 0) {
		return 0
	}
	TimeIntervalActionScriptCondition__initFields(this)
	var l_actionNode int64 = DomSearchHelper__s_getNode_2__hSU(TimeIntervalActionScriptConditionData__sget_NAME(), jm_getChildNodes_0(l_node))
	_ = l_actionNode
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_actionNode != 0))) {
		var l_nodeList int64 = jm_getChildNodes_0(l_actionNode)
		_ = l_nodeList
		if (jexc != 0) {
			return 0
		}
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N70347 bool = true
			_ = jfirst_N70347
			for {
				if (!jfirst_N70347) {
					l_index = ji((l_index + 1))
				}
				jfirst_N70347 = false
				if (!jt(jb((l_index < jm_getLength_0(l_nodeList))))) {
					break
				}
				var l_childNode int64 = jm_item_1__hI(l_nodeList, l_index)
				_ = l_childNode
				if (jexc != 0) {
					break
				}
				if jt(jb((jm_compareTo_1__hS(jm_getNodeName_0(l_childNode), TimeIntervalActionScriptConditionData__sget_TIME()) == 0))) {
					var l_interval int64 = DomNodeHelper__s_getTextNodeValue_1__hO(l_childNode)
					_ = l_interval
					if (jexc != 0) {
						break
					}
					jm_setTimeDelayHelper_1__hO(this, TimeDelayHelper__new_1(Integer__s_valueOfString_1(l_interval)))
					if (jexc != 0) {
						break
					}
				} else {
					jthrow(Exception__new_1(jr_literal(&jls_0872a1a24b28, "Time Interval Action Script Condition Unknown Node")))
					if (jexc != 0) {
						break
					}
				}
			}
		}
		if (jexc != 0) {
			return 0
		}
	} else {
		jthrow(Exception__new_1(jr_literal(&jls_1c4a2b86ec23, "Time Interval Action Script Condition Node Null")))
		if (jexc != 0) {
			return 0
		}
	}
	jm_init_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TimeIntervalActionScriptCondition__new_1(p_node int64) int64 {
	TimeIntervalActionScriptCondition__clinit()
	var this int64 = jnew(jcid_TimeIntervalActionScriptCondition, jsize_TimeIntervalActionScriptCondition)
	_ = this
	TimeIntervalActionScriptCondition__init_1(this, p_node)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TimeIntervalActionScriptCondition__init_0(this int64) int64 {
	BasicProfileActionScriptCondition__init_1(this, TimeIntervalActionScriptCondition__sget_NAME())
	if (jexc != 0) {
		return 0
	}
	TimeIntervalActionScriptCondition__initFields(this)
	jm_setTimeDelayHelper_1__hO(this, TimeDelayHelper__new_1(0))
	if (jexc != 0) {
		return 0
	}
	jm_init_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TimeIntervalActionScriptCondition__new_0() int64 {
	TimeIntervalActionScriptCondition__clinit()
	var this int64 = jnew(jcid_TimeIntervalActionScriptCondition, jsize_TimeIntervalActionScriptCondition)
	_ = this
	TimeIntervalActionScriptCondition__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TimeIntervalActionScriptCondition__m_init_0(this int64) int64 {
	TimeIntervalActionScriptCondition__uset_timeIntervalActionScriptConditionJPanel(this, TimeIntervalActionScriptConditionJPanel__new_1(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TimeIntervalActionScriptCondition__m_showDialog_0(this int64) int64 {
	jm_setVisible_1__hZ(jm_getTimeIntervalActionJDialog_0(TimeIntervalActionScriptCondition__uget_timeIntervalActionScriptConditionJPanel(this)), 1)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TimeIntervalActionScriptCondition__m_toHashMap_0(this int64) int64 {
	var l_hashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, TimeIntervalActionScriptConditionData__sget_TIME(), jr_strOfLong(jgetf_delay(TimeIntervalActionScriptCondition__uget_timeHelper(this))))
	if (jexc != 0) {
		return 0
	}
	jm_putF_3__hSOS(TimeIntervalActionScriptCondition__uget_logUtil(this), jr_concat(jr_literal(&jls_db1fb5379553, "HashMap: "), jm_toString_0(l_hashMap)), this, jr_literal(&jls_07ac7199ab67, "toHashMap()"))
	if (jexc != 0) {
		return 0
	}
	return l_hashMap
	return 0
	return 0
}
func TimeIntervalActionScriptCondition__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	var l_node int64 = BasicProfileActionScriptCondition__m_toXmlNode_1__hO(this, l_document)
	_ = l_node
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hU(l_node, ModDomHelper__s_createNodeWithValueNodes_3__hOSO(l_document, TimeIntervalActionScriptConditionData__sget_NAME(), jm_toHashMap_0(this)))
	if (jexc != 0) {
		return 0
	}
	return l_node
	return 0
	return 0
}
func TimeIntervalActionScriptCondition__m_log_0(this int64) int64 {
	jm_putF_3__hSOS(TimeIntervalActionScriptCondition__uget_logUtil(this), jr_concat(jr_literal(&jls_513a8ebfbcef, "Time Interval: "), jr_strOfLong(jgetf_delay(TimeIntervalActionScriptCondition__uget_timeHelper(this)))), this, jr_literal(&jls_8bc6a02b08ab, "log"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TimeIntervalActionScriptCondition__m_getTimeDelayHelper_0(this int64) int64 {
	return TimeIntervalActionScriptCondition__uget_timeHelper(this)
	return 0
	return 0
}
func TimeIntervalActionScriptCondition__m_setTimeDelayHelper_1__pO(this int64, p_timeHelper int64) int64 {
	var l_timeHelper int64 = p_timeHelper
	_ = l_timeHelper
	TimeIntervalActionScriptCondition__uset_timeHelper(this, l_timeHelper)
	return 0
	return 0
}
func TimeIntervalActionScriptCondition__m_shouldProcess_1__pO(this int64, p_frame int64) int64 {
	var l_frame int64 = p_frame
	_ = l_frame
	var l_timeHelper int64 = jm_getTimeDelayHelper_0(this)
	_ = l_timeHelper
	if (jexc != 0) {
		return 0
	}
	if jt(jm_isTimeTNT_0(l_timeHelper)) {
		jm_setStartTimeTNT_0(l_timeHelper)
		if (jexc != 0) {
			return 0
		}
		return BasicProfileActionScriptCondition__m_shouldProcess_1__hO(this, l_frame)
	}
	return 0
	return 0
	return 0
}
var jls_ce1d80b75344 int64 = 0
var jls_0872a1a24b28 int64 = 0
var jls_1c4a2b86ec23 int64 = 0
var jls_db1fb5379553 int64 = 0
var jls_07ac7199ab67 int64 = 0
var jls_513a8ebfbcef int64 = 0
var jls_8bc6a02b08ab int64 = 0

