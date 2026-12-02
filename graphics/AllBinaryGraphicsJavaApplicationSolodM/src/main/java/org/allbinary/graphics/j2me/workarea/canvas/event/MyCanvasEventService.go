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
// jpackage org.allbinary.graphics.j2me.workarea.canvas.event
// jclass MyCanvasEventService extends Object
var MyCanvasEventService__sinit int64 = 0
var MyCanvasEventService__sv_listenerList int64 = 0
func MyCanvasEventService__sget_listenerList() int64 {
	MyCanvasEventService__clinit()
	return MyCanvasEventService__sv_listenerList
	return 0
}
func MyCanvasEventService__sset_listenerList(v int64) int64 {
	MyCanvasEventService__clinit()
	MyCanvasEventService__sv_listenerList = v
	return v
	return 0
}
var MyCanvasEventService__sv_DELETE int64 = 0
func MyCanvasEventService__sget_DELETE() int64 {
	MyCanvasEventService__clinit()
	return MyCanvasEventService__sv_DELETE
	return 0
}
func MyCanvasEventService__sset_DELETE(v int64) int64 {
	MyCanvasEventService__clinit()
	MyCanvasEventService__sv_DELETE = v
	return v
	return 0
}
var MyCanvasEventService__sv_DUPLICATE int64 = 0
func MyCanvasEventService__sget_DUPLICATE() int64 {
	MyCanvasEventService__clinit()
	return MyCanvasEventService__sv_DUPLICATE
	return 0
}
func MyCanvasEventService__sset_DUPLICATE(v int64) int64 {
	MyCanvasEventService__clinit()
	MyCanvasEventService__sv_DUPLICATE = v
	return v
	return 0
}
var MyCanvasEventService__sv_SELECT int64 = 0
func MyCanvasEventService__sget_SELECT() int64 {
	MyCanvasEventService__clinit()
	return MyCanvasEventService__sv_SELECT
	return 0
}
func MyCanvasEventService__sset_SELECT(v int64) int64 {
	MyCanvasEventService__clinit()
	MyCanvasEventService__sv_SELECT = v
	return v
	return 0
}
var MyCanvasEventService__sv_ROTATE int64 = 0
func MyCanvasEventService__sget_ROTATE() int64 {
	MyCanvasEventService__clinit()
	return MyCanvasEventService__sv_ROTATE
	return 0
}
func MyCanvasEventService__sset_ROTATE(v int64) int64 {
	MyCanvasEventService__clinit()
	MyCanvasEventService__sv_ROTATE = v
	return v
	return 0
}
var MyCanvasEventService__sv_EXPLODE int64 = 0
func MyCanvasEventService__sget_EXPLODE() int64 {
	MyCanvasEventService__clinit()
	return MyCanvasEventService__sv_EXPLODE
	return 0
}
func MyCanvasEventService__sset_EXPLODE(v int64) int64 {
	MyCanvasEventService__clinit()
	MyCanvasEventService__sv_EXPLODE = v
	return v
	return 0
}
var MyCanvasEventService__sv_AUTOEXPLODE int64 = 0
func MyCanvasEventService__sget_AUTOEXPLODE() int64 {
	MyCanvasEventService__clinit()
	return MyCanvasEventService__sv_AUTOEXPLODE
	return 0
}
func MyCanvasEventService__sset_AUTOEXPLODE(v int64) int64 {
	MyCanvasEventService__clinit()
	MyCanvasEventService__sv_AUTOEXPLODE = v
	return v
	return 0
}
var MyCanvasEventService__sv_CENTER int64 = 0
func MyCanvasEventService__sget_CENTER() int64 {
	MyCanvasEventService__clinit()
	return MyCanvasEventService__sv_CENTER
	return 0
}
func MyCanvasEventService__sset_CENTER(v int64) int64 {
	MyCanvasEventService__clinit()
	MyCanvasEventService__sv_CENTER = v
	return v
	return 0
}
func MyCanvasEventService__clinit() int64 {
	if (MyCanvasEventService__sinit != 0) {
		return 0
	}
	MyCanvasEventService__sinit = 1
	Object__clinit()
	MyCanvasEventService__sv_listenerList = EventListenerList__new_0()
	MyCanvasEventService__sv_DELETE = jr_literal(&jls_9bead2a5e7c0, "delete")
	MyCanvasEventService__sv_DUPLICATE = jr_literal(&jls_b86574f1fa36, "duplicate")
	MyCanvasEventService__sv_SELECT = jr_literal(&jls_134fc9afb5cc, "select")
	MyCanvasEventService__sv_ROTATE = jr_literal(&jls_e787499596f6, "rotate")
	MyCanvasEventService__sv_EXPLODE = jr_literal(&jls_3bac9a0363c7, "explode")
	MyCanvasEventService__sv_AUTOEXPLODE = jr_literal(&jls_acf23c1241c4, "autoExplode")
	MyCanvasEventService__sv_CENTER = jr_literal(&jls_86eb1e2d21f9, "center")
	return 0
	return 0
}
func MyCanvasEventService__initFields(this int64) int64 {
	return 0
	return 0
}
func MyCanvasEventService__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	MyCanvasEventService__initFields(this)
	return 0
	return 0
}
func MyCanvasEventService__new_0() int64 {
	MyCanvasEventService__clinit()
	var this int64 = jnew(jcid_MyCanvasEventService, jsize_MyCanvasEventService)
	_ = this
	MyCanvasEventService__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MyCanvasEventService__s_addListener_1__pO(p_listener int64) int64 {
	MyCanvasEventService__clinit()
	var l_listener int64 = p_listener
	_ = l_listener
	jm_add_2__hOO(MyCanvasEventService__sget_listenerList(), jr_classNameOf(l_listener), l_listener)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MyCanvasEventService__s_removeListener_1__pO(p_listener int64) int64 {
	MyCanvasEventService__clinit()
	var l_listener int64 = p_listener
	_ = l_listener
	jm_remove_2__hOO(MyCanvasEventService__sget_listenerList(), jr_classNameOf(l_listener), l_listener)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MyCanvasEventService__s_fire_1__pO(p_evt int64) int64 {
	MyCanvasEventService__clinit()
	var l_evt int64 = p_evt
	_ = l_evt
	var l_listeners int64 = jm_getListenerList_0(MyCanvasEventService__uget_listenerList(0))
	_ = l_listeners
	if (jexc != 0) {
		return 0
	}
	{
		var l_i int64 = 0
		_ = l_i
		var jfirst_N67262 bool = true
		_ = jfirst_N67262
		for {
			if (!jfirst_N67262) {
				l_i = ji((l_i + 2))
			}
			jfirst_N67262 = false
			if (!jt(jb((l_i < jr_alen(l_listeners))))) {
				break
			}
			if jt(jb((jr_aget(l_listeners, l_i) == jr_classNameOf(jr_aget(l_listeners, ji((l_i + 1))))))) {
				if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(l_evt), MyCanvasEventService__sget_DELETE()) == 0))) {
					jm_delete_1__hO((jr_aget(l_listeners, ji((l_i + 1)))), l_evt)
					if (jexc != 0) {
						break
					}
				} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(l_evt), MyCanvasEventService__sget_DUPLICATE()) == 0))) {
					jm_duplicate_1__hO((jr_aget(l_listeners, ji((l_i + 1)))), l_evt)
					if (jexc != 0) {
						break
					}
				} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(l_evt), MyCanvasEventService__sget_SELECT()) == 0))) {
					jm_select_1__hO((jr_aget(l_listeners, ji((l_i + 1)))), l_evt)
					if (jexc != 0) {
						break
					}
				} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(l_evt), MyCanvasEventService__sget_ROTATE()) == 0))) {
					jm_rotate_1__hO((jr_aget(l_listeners, ji((l_i + 1)))), l_evt)
					if (jexc != 0) {
						break
					}
				} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(l_evt), MyCanvasEventService__sget_EXPLODE()) == 0))) {
					jm_explode_1__hO((jr_aget(l_listeners, ji((l_i + 1)))), l_evt)
					if (jexc != 0) {
						break
					}
				} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(l_evt), MyCanvasEventService__sget_AUTOEXPLODE()) == 0))) {
					jm_autoExplode_1__hO((jr_aget(l_listeners, ji((l_i + 1)))), l_evt)
					if (jexc != 0) {
						break
					}
				} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(l_evt), MyCanvasEventService__sget_CENTER()) == 0))) {
					jm_center_1__hO((jr_aget(l_listeners, ji((l_i + 1)))), l_evt)
					if (jexc != 0) {
						break
					}
				}
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_9bead2a5e7c0 int64 = 0
var jls_b86574f1fa36 int64 = 0
var jls_134fc9afb5cc int64 = 0
var jls_e787499596f6 int64 = 0
var jls_3bac9a0363c7 int64 = 0
var jls_acf23c1241c4 int64 = 0
var jls_86eb1e2d21f9 int64 = 0

