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
// jclass ToolFactory extends Object
// jfield ToolFactory logUtil commonStrings selectedTool tool SELECTED_LABEL
var ToolFactory__sinit int64 = 0
var ToolFactory__sv_instance int64 = 0
func ToolFactory__sget_instance() int64 {
	ToolFactory__clinit()
	return ToolFactory__sv_instance
	return 0
}
func ToolFactory__sset_instance(v int64) int64 {
	ToolFactory__clinit()
	ToolFactory__sv_instance = v
	return v
	return 0
}
func ToolFactory__clinit() int64 {
	if (ToolFactory__sinit != 0) {
		return 0
	}
	ToolFactory__sinit = 1
	Object__clinit()
	ToolFactory__sv_instance = ToolFactory__new_0()
	return 0
	return 0
}
func ToolFactory__initFields(this int64) int64 {
	ToolFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	ToolFactory__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	ToolFactory__uset_selectedTool(this, 0)
	if (jexc != 0) {
		return 0
	}
	ToolFactory__uset_tool(this, 0)
	if (jexc != 0) {
		return 0
	}
	ToolFactory__uset_SELECTED_LABEL(this, jr_literal(&jls_86244ed43232, "Selected: "))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ToolFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return ToolFactory__initFields(this)
	return 0
}
func ToolFactory__new_0() int64 {
	ToolFactory__clinit()
	var this int64 = jnew(jcid_ToolFactory, jsize_ToolFactory)
	_ = this
	ToolFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ToolFactory__s_getInstance_0() int64 {
	ToolFactory__clinit()
	return ToolFactory__sget_instance()
	return 0
	return 0
}
func ToolFactory__m_setSelectedTool_1__pS(this int64, p_tool int64) int64 {
	var l_tool int64 = p_tool
	_ = l_tool
	for {
		jm_setStatus_1__hS(StatusFactory__s_getInstance_0(), jr_concat(ToolFactory__uget_SELECTED_LABEL(this), l_tool))
		if (jexc != 0) {
			break
		}
		ToolFactory__uset_tool(this, l_tool)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(ToolFactory__uget_logUtil(this), jgetf_EXCEPTION(ToolFactory__uget_commonStrings(this)), this, jr_literal(&jls_959b7550b215, "setSelectionTool"), l_e)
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
func ToolFactory__m_getSelectedToolFactory_0(this int64) int64 {
	jm_setStatus_1__hS(StatusFactory__s_getInstance_0(), jr_concat(jr_literal(&jls_87ceb2b87d08, "Tool In Use: "), ToolFactory__uget_tool(this)))
	if (jexc != 0) {
		return 0
	}
	if jt(jb((ToolFactory__uget_tool(this) != 0))) {
		ToolFactory__uset_selectedTool(this, jm_getInstance_1__hS(GraphicItemFactory__s_getInstance_0(), ToolFactory__uget_tool(this)))
		if (jexc != 0) {
			return 0
		}
		jm_putF_3__hSOS(ToolFactory__uget_logUtil(this), jr_concat(jr_literal(&jls_284ce216bfb2, "New Tool: "), jr_strOf(ToolFactory__uget_selectedTool(this))), this, jr_literal(&jls_a2f20c2b65ea, "getSelectedToolFactory"))
		if (jexc != 0) {
			return 0
		}
		return ToolFactory__uget_selectedTool(this)
	} else {
		return 0
	}
	return 0
	return 0
}
var jls_86244ed43232 int64 = 0
var jls_959b7550b215 int64 = 0
var jls_87ceb2b87d08 int64 = 0
var jls_284ce216bfb2 int64 = 0
var jls_a2f20c2b65ea int64 = 0

