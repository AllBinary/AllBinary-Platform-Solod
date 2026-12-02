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
// jpackage org.allbinary.graphics.j2me.workarea
// jclass WorkAreaDom extends Object
// jfield WorkAreaDom name canvasNodeList
var WorkAreaDom__sinit int64 = 0
var WorkAreaDom__sv_WORKAREA int64 = 0
func WorkAreaDom__sget_WORKAREA() int64 {
	WorkAreaDom__clinit()
	return WorkAreaDom__sv_WORKAREA
	return 0
}
func WorkAreaDom__sset_WORKAREA(v int64) int64 {
	WorkAreaDom__clinit()
	WorkAreaDom__sv_WORKAREA = v
	return v
	return 0
}
var WorkAreaDom__sv_NAME int64 = 0
func WorkAreaDom__sget_NAME() int64 {
	WorkAreaDom__clinit()
	return WorkAreaDom__sv_NAME
	return 0
}
func WorkAreaDom__sset_NAME(v int64) int64 {
	WorkAreaDom__clinit()
	WorkAreaDom__sv_NAME = v
	return v
	return 0
}
var WorkAreaDom__sv_FRAMES int64 = 0
func WorkAreaDom__sget_FRAMES() int64 {
	WorkAreaDom__clinit()
	return WorkAreaDom__sv_FRAMES
	return 0
}
func WorkAreaDom__sset_FRAMES(v int64) int64 {
	WorkAreaDom__clinit()
	WorkAreaDom__sv_FRAMES = v
	return v
	return 0
}
func WorkAreaDom__clinit() int64 {
	if (WorkAreaDom__sinit != 0) {
		return 0
	}
	WorkAreaDom__sinit = 1
	Object__clinit()
	WorkAreaDom__sv_WORKAREA = jr_literal(&jls_59370bd855ca, "workArea")
	WorkAreaDom__sv_NAME = jr_literal(&jls_984fecde60a1, "name")
	WorkAreaDom__sv_FRAMES = jr_literal(&jls_096d66fdb46d, "frames")
	return 0
	return 0
}
func WorkAreaDom__initFields(this int64) int64 {
	return 0
	return 0
}
func WorkAreaDom__init_1(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	WorkAreaDom__initFields(this)
	var l_workAreaNodeList int64 = jm_getElementsByTagName_1__hS(l_document, WorkAreaDom__uget_WORKAREA(this))
	_ = l_workAreaNodeList
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_workAreaNodeList != 0))) {
		var l_numberOfworkAreas int64 = jm_getLength_0(l_workAreaNodeList)
		_ = l_numberOfworkAreas
		if (jexc != 0) {
			return 0
		}
		if jt(jb((l_numberOfworkAreas == 1))) {
			var l_numberOfNodes int64 = jm_getLength_0(l_workAreaNodeList)
			_ = l_numberOfNodes
			if (jexc != 0) {
				return 0
			}
			var l_nameNode int64 = jm_searchNodeList_2__hSU(DomHelper__s_getInstance_0(), WorkAreaDom__uget_NAME(this), jm_getChildNodes_0(jm_item_1__hI(l_workAreaNodeList, 0)))
			_ = l_nameNode
			if (jexc != 0) {
				return 0
			}
			var l_nameTextNode int64 = jm_getFirstChild_0(l_nameNode)
			_ = l_nameTextNode
			if (jexc != 0) {
				return 0
			}
			WorkAreaDom__uset_name(this, jm_getNodeValue_0(l_nameTextNode))
			if (jexc != 0) {
				return 0
			}
		} else {
			jthrow(Exception__new_1(jr_concat(jr_literal(&jls_47f57f70a98b, "Wrong Number of WorkAreas: "), jr_strOfLong(l_numberOfworkAreas))))
			if (jexc != 0) {
				return 0
			}
		}
		WorkAreaDom__uset_canvasNodeList(this, jm_getChildrenWithoutTextNodes_2__hSU(DomHelper__s_getInstance_0(), WorkAreaDom__sget_FRAMES(), jm_getChildNodes_0(jm_item_1__hI(l_workAreaNodeList, 0))))
		if (jexc != 0) {
			return 0
		}
	} else {
		jthrow(Exception__new_1(jr_literal(&jls_8b07b1160b6c, "workArea Node Not Found")))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func WorkAreaDom__new_1(p_document int64) int64 {
	WorkAreaDom__clinit()
	var this int64 = jnew(jcid_WorkAreaDom, jsize_WorkAreaDom)
	_ = this
	WorkAreaDom__init_1(this, p_document)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func WorkAreaDom__m_getName_0(this int64) int64 {
	return WorkAreaDom__uget_name(this)
	return 0
	return 0
}
func WorkAreaDom__m_getCanvasNodes_0(this int64) int64 {
	return WorkAreaDom__uget_canvasNodeList(this)
	return 0
	return 0
}
var jls_59370bd855ca int64 = 0
var jls_984fecde60a1 int64 = 0
var jls_096d66fdb46d int64 = 0
var jls_47f57f70a98b int64 = 0
var jls_8b07b1160b6c int64 = 0

