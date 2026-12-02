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
// jpackage org.allbinary.logic.communication.java.vm.stats
// jclass JvmStatisticsView extends JvmStatisticsMapping implements DomNodeInterface
var JvmStatisticsView__sinit int64 = 0
func JvmStatisticsView__clinit() int64 {
	if (JvmStatisticsView__sinit != 0) {
		return 0
	}
	JvmStatisticsView__sinit = 1
	JvmStatisticsMapping__clinit()
	return 0
	return 0
}
func JvmStatisticsView__initFields(this int64) int64 {
	return 0
	return 0
}
func JvmStatisticsView__init_0(this int64) int64 {
	JvmStatisticsMapping__init_0(this)
	if (jexc != 0) {
		return 0
	}
	JvmStatisticsView__initFields(this)
	return 0
	return 0
}
func JvmStatisticsView__new_0() int64 {
	JvmStatisticsView__clinit()
	var this int64 = jnew(jcid_JvmStatisticsView, jsize_JvmStatisticsView)
	_ = this
	JvmStatisticsView__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func JvmStatisticsView__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	var l_hashMap int64 = jm_toHashMap_0(this)
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	var l_node int64 = ModDomHelper__s_createNameValueNodes_3__hOSO(l_document, JvmStatisticsData__sget_NAME(), l_hashMap)
	_ = l_node
	if (jexc != 0) {
		return 0
	}
	return l_node
	return 0
	return 0
}

