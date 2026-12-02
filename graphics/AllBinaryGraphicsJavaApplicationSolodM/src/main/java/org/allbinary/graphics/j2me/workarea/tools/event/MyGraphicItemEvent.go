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
// jpackage org.allbinary.graphics.j2me.workarea.tools.event
// jclass MyGraphicItemEvent extends EventObject
var MyGraphicItemEvent__sinit int64 = 0
func MyGraphicItemEvent__clinit() int64 {
	if (MyGraphicItemEvent__sinit != 0) {
		return 0
	}
	MyGraphicItemEvent__sinit = 1
	EventObject__clinit()
	return 0
	return 0
}
func MyGraphicItemEvent__initFields(this int64) int64 {
	return 0
	return 0
}
func MyGraphicItemEvent__init_1(this int64, p_source int64) int64 {
	var l_source int64 = p_source
	_ = l_source
	EventObject__init_1(this, l_source)
	if (jexc != 0) {
		return 0
	}
	MyGraphicItemEvent__initFields(this)
	return 0
	return 0
}
func MyGraphicItemEvent__new_1(p_source int64) int64 {
	MyGraphicItemEvent__clinit()
	var this int64 = jnew(jcid_MyGraphicItemEvent, jsize_MyGraphicItemEvent)
	_ = this
	MyGraphicItemEvent__init_1(this, p_source)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MyGraphicItemEvent__m_getSource_0(this int64) int64 {
	return EventObject__m_getSource_0(this)
	return 0
	return 0
}
func MyGraphicItemEvent__m_toString_0(this int64) int64 {
	return EventObject__m_toString_0(this)
	return 0
	return 0
}
func MyGraphicItemEvent__m_getCommand_0(this int64) int64 {
	var l_myEventSource int64 = jm_getSource_0(this)
	_ = l_myEventSource
	if (jexc != 0) {
		return 0
	}
	return jm_getCommand_0(l_myEventSource)
	return 0
	return 0
}
func MyGraphicItemEvent__m_getTreeNode_0(this int64) int64 {
	var l_myEventSource int64 = jm_getSource_0(this)
	_ = l_myEventSource
	if (jexc != 0) {
		return 0
	}
	return jm_getTreeNode_0(l_myEventSource)
	return 0
	return 0
}
func MyGraphicItemEvent__m_getAngle_0(this int64) int64 {
	var l_myEventSource int64 = jm_getSource_0(this)
	_ = l_myEventSource
	if (jexc != 0) {
		return 0
	}
	return jm_getAngle_0(l_myEventSource)
	return 0
	return 0
}

