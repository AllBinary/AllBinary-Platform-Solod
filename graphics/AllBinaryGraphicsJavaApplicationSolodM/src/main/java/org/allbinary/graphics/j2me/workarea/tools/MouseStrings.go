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
// jpackage org.allbinary.graphics.j2me.workarea.tools
// jclass MouseStrings extends Object
// jfield MouseStrings MOUSE_PRESSED MOUSE_RELEASED MOUSE_CLICKED MOUSE_DRAGGED MOUSE_MOVED MOUSE_PRESSED_LABEL MOUSE_RELEASED_LABEL MOUSE_CLICKED_LABEL MOUSE_DRAGGED_LABEL MOUSE_MOVED_LABEL
var MouseStrings__sinit int64 = 0
var MouseStrings__sv_instance int64 = 0
func MouseStrings__sget_instance() int64 {
	MouseStrings__clinit()
	return MouseStrings__sv_instance
	return 0
}
func MouseStrings__sset_instance(v int64) int64 {
	MouseStrings__clinit()
	MouseStrings__sv_instance = v
	return v
	return 0
}
func MouseStrings__clinit() int64 {
	if (MouseStrings__sinit != 0) {
		return 0
	}
	MouseStrings__sinit = 1
	Object__clinit()
	MouseStrings__sv_instance = MouseStrings__new_0()
	return 0
	return 0
}
func MouseStrings__initFields(this int64) int64 {
	MouseStrings__uset_MOUSE_PRESSED(this, jr_literal(&jls_0e1bcd544944, "mousePressed"))
	if (jexc != 0) {
		return 0
	}
	MouseStrings__uset_MOUSE_RELEASED(this, jr_literal(&jls_36d84c13c8d3, "mouseReleased"))
	if (jexc != 0) {
		return 0
	}
	MouseStrings__uset_MOUSE_CLICKED(this, jr_literal(&jls_78bd9d60364d, "mouseClicked"))
	if (jexc != 0) {
		return 0
	}
	MouseStrings__uset_MOUSE_DRAGGED(this, jr_literal(&jls_d0c39921f515, "mouseDragged"))
	if (jexc != 0) {
		return 0
	}
	MouseStrings__uset_MOUSE_MOVED(this, jr_literal(&jls_9cb38540bc95, "mouseMoved"))
	if (jexc != 0) {
		return 0
	}
	MouseStrings__uset_MOUSE_PRESSED_LABEL(this, jr_concat(jr_literal(&jls_1eef8f72a253, "MousePressed"), jgetf_COLON_SEP(CommonSeps__s_getInstance_0())))
	if (jexc != 0) {
		return 0
	}
	MouseStrings__uset_MOUSE_RELEASED_LABEL(this, jr_concat(jr_literal(&jls_6f7dfc926691, "MouseReleased"), jgetf_COLON_SEP(CommonSeps__s_getInstance_0())))
	if (jexc != 0) {
		return 0
	}
	MouseStrings__uset_MOUSE_CLICKED_LABEL(this, jr_concat(jr_literal(&jls_200ed2661111, "MouseClicked"), jgetf_COLON_SEP(CommonSeps__s_getInstance_0())))
	if (jexc != 0) {
		return 0
	}
	MouseStrings__uset_MOUSE_DRAGGED_LABEL(this, jr_concat(jr_literal(&jls_18697d60f342, "MouseDragged"), jgetf_COLON_SEP(CommonSeps__s_getInstance_0())))
	if (jexc != 0) {
		return 0
	}
	MouseStrings__uset_MOUSE_MOVED_LABEL(this, jr_concat(jr_literal(&jls_575404275a4a, "MouseMoved"), jgetf_COLON_SEP(CommonSeps__s_getInstance_0())))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MouseStrings__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return MouseStrings__initFields(this)
	return 0
}
func MouseStrings__new_0() int64 {
	MouseStrings__clinit()
	var this int64 = jnew(jcid_MouseStrings, jsize_MouseStrings)
	_ = this
	MouseStrings__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MouseStrings__s_getInstance_0() int64 {
	MouseStrings__clinit()
	return MouseStrings__sget_instance()
	return 0
	return 0
}
var jls_0e1bcd544944 int64 = 0
var jls_36d84c13c8d3 int64 = 0
var jls_78bd9d60364d int64 = 0
var jls_d0c39921f515 int64 = 0
var jls_9cb38540bc95 int64 = 0
var jls_1eef8f72a253 int64 = 0
var jls_6f7dfc926691 int64 = 0
var jls_200ed2661111 int64 = 0
var jls_18697d60f342 int64 = 0
var jls_575404275a4a int64 = 0

