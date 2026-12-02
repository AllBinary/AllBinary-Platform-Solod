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
// jclass WorkAreaJPanel extends JPanel implements WorkAreaJPanelInterface MyCanvasEventListener EventListener Runnable
// jfield WorkAreaJPanel logUtil canvasJPanelList canvasHolderJPanel name selectedFrame propertiesJPanel workAreaJTreeJPanel isPlaying innerJPanel
var WorkAreaJPanel__sinit int64 = 0
var WorkAreaJPanel__sv_document int64 = 0
func WorkAreaJPanel__sget_document() int64 {
	WorkAreaJPanel__clinit()
	return WorkAreaJPanel__sv_document
	return 0
}
func WorkAreaJPanel__sset_document(v int64) int64 {
	WorkAreaJPanel__clinit()
	WorkAreaJPanel__sv_document = v
	return v
	return 0
}
func WorkAreaJPanel__clinit() int64 {
	if (WorkAreaJPanel__sinit != 0) {
		return 0
	}
	WorkAreaJPanel__sinit = 1
	JPanel__clinit()
	return 0
	return 0
}
func WorkAreaJPanel__initFields(this int64) int64 {
	WorkAreaJPanel__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	WorkAreaJPanel__uset_isPlaying(this, 0)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func WorkAreaJPanel__init_4(this int64, p_name int64, p_dimension int64, p_x int64, p_y int64) int64 {
	var l_name int64 = p_name
	_ = l_name
	var l_dimension int64 = p_dimension
	_ = l_dimension
	var l_x int64 = p_x
	_ = l_x
	var l_y int64 = p_y
	_ = l_y
	JPanel__init_0(this)
	if (jexc != 0) {
		return 0
	}
	WorkAreaJPanel__initFields(this)
	for {
		jm_initComponents_0(this)
		if (jexc != 0) {
			break
		}
		WorkAreaJPanel__uset_name(this, l_name)
		jm_initMyComponents_1__hO(this, l_dimension)
		if (jexc != 0) {
			break
		}
		WorkAreaJPanel__uset_workAreaJTreeJPanel(this, WorkAreaJTreeJPanel__new_1(WorkAreaJPanel__uget_name(this)))
		if (jexc != 0) {
			break
		}
		var l_canvasJPanel int64 = CanvasJPanel__new_4(WorkAreaJPanel__uget_workAreaJTreeJPanel(this), jm_getSize_0(this), l_x, l_y)
		_ = l_canvasJPanel
		if (jexc != 0) {
			break
		}
		jm_add_1__hO(WorkAreaJPanel__uget_canvasJPanelList(this), l_canvasJPanel)
		if (jexc != 0) {
			break
		}
		WorkAreaJPanel__uset_selectedFrame(this, 0)
		jm_set_1__hO(WorkAreaJPanel__uget_propertiesJPanel(this), WorkAreaJPanel__uget_workAreaJTreeJPanel(this))
		if (jexc != 0) {
			break
		}
		jm_add_1__hO(WorkAreaJPanel__uget_canvasHolderJPanel(this), l_canvasJPanel)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jthrow(l_e)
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
func WorkAreaJPanel__new_4(p_name int64, p_dimension int64, p_x int64, p_y int64) int64 {
	WorkAreaJPanel__clinit()
	var this int64 = jnew(jcid_WorkAreaJPanel, jsize_WorkAreaJPanel)
	_ = this
	WorkAreaJPanel__init_4(this, p_name, p_dimension, p_x, p_y)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func WorkAreaJPanel__init_2(this int64, p_workAreaDom int64, p_dimension int64) int64 {
	var l_workAreaDom int64 = p_workAreaDom
	_ = l_workAreaDom
	var l_dimension int64 = p_dimension
	_ = l_dimension
	JPanel__init_0(this)
	if (jexc != 0) {
		return 0
	}
	WorkAreaJPanel__initFields(this)
	for {
		jm_initComponents_0(this)
		if (jexc != 0) {
			break
		}
		WorkAreaJPanel__uset_name(this, jm_getName_0(l_workAreaDom))
		if (jexc != 0) {
			break
		}
		jm_initMyComponents_1__hO(this, l_dimension)
		if (jexc != 0) {
			break
		}
		var l_canvasNodeList int64 = jm_getCanvasNodes_0(l_workAreaDom)
		_ = l_canvasNodeList
		if (jexc != 0) {
			break
		}
		var l_numberOfFrames int64 = jm_size_0(l_canvasNodeList)
		_ = l_numberOfFrames
		if (jexc != 0) {
			break
		}
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N75398 bool = true
			_ = jfirst_N75398
			for {
				if (!jfirst_N75398) {
					l_index = ji((l_index + 1))
				}
				jfirst_N75398 = false
				if (!jt(jb((l_index < l_numberOfFrames)))) {
					break
				}
				var l_node int64 = jm_get_1__hI(l_canvasNodeList, l_index)
				_ = l_node
				if (jexc != 0) {
					break
				}
				var l_canvasJPanel int64 = CanvasJPanel__new_3(WorkAreaJPanel__uget_workAreaJTreeJPanel(this), jm_getSize_0(this), CanvasDom__new_1(l_node))
				_ = l_canvasJPanel
				if (jexc != 0) {
					break
				}
				jm_add_1__hO(WorkAreaJPanel__uget_canvasJPanelList(this), l_canvasJPanel)
				if (jexc != 0) {
					break
				}
			}
		}
		if (jexc != 0) {
			break
		}
		WorkAreaJPanel__uset_selectedFrame(this, 0)
		jm_add_1__hO(WorkAreaJPanel__uget_canvasHolderJPanel(this), jm_getCurrentFrame_0(this))
		if (jexc != 0) {
			break
		}
		jm_set_1__hO(WorkAreaJPanel__uget_propertiesJPanel(this), WorkAreaJPanel__uget_workAreaJTreeJPanel(this))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(LOGGING__s_contains_1__hU(LOGGING__sget_LOADINGERROR())) {
			jm_put_4__hSOSU(WorkAreaJPanel__uget_logUtil(this), jr_literal(&jls_45ba6e281b1f, "Constructor Error"), this, jr_literal(&jls_a2a6846f990a, "WorkAreaJPanel"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		jthrow(l_e)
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
func WorkAreaJPanel__new_2(p_workAreaDom int64, p_dimension int64) int64 {
	WorkAreaJPanel__clinit()
	var this int64 = jnew(jcid_WorkAreaJPanel, jsize_WorkAreaJPanel)
	_ = this
	WorkAreaJPanel__init_2(this, p_workAreaDom, p_dimension)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func WorkAreaJPanel__m_initMyComponents_1__pO(this int64, p_dimension int64) int64 {
	var l_dimension int64 = p_dimension
	_ = l_dimension
	WorkAreaJPanel__uset_workAreaJTreeJPanel(this, WorkAreaJTreeJPanel__new_1(WorkAreaJPanel__uget_name(this)))
	if (jexc != 0) {
		return 0
	}
	WorkAreaJPanel__uset_canvasHolderJPanel(this, JPanel__new_0())
	if (jexc != 0) {
		return 0
	}
	jm_setSize_1__hO(WorkAreaJPanel__uget_canvasHolderJPanel(this), l_dimension)
	if (jexc != 0) {
		return 0
	}
	jm_setLayout_1__hO(WorkAreaJPanel__uget_canvasHolderJPanel(this), GridLayout__new_2(1, 1))
	if (jexc != 0) {
		return 0
	}
	jm_setSize_1__hO(this, l_dimension)
	if (jexc != 0) {
		return 0
	}
	WorkAreaJPanel__uset_canvasJPanelList(this, LinkedList__new_0())
	if (jexc != 0) {
		return 0
	}
	var l_gridBagLayout int64 = GridBagLayout__new_0()
	_ = l_gridBagLayout
	if (jexc != 0) {
		return 0
	}
	var l_gridBagConstraints int64 = GridBagConstraints__new_0()
	_ = l_gridBagConstraints
	if (jexc != 0) {
		return 0
	}
	jm_setLayout_1__hO(WorkAreaJPanel__uget_innerJPanel(this), l_gridBagLayout)
	if (jexc != 0) {
		return 0
	}
	jsetf_gridx(l_gridBagConstraints, 0)
	jsetf_gridy(l_gridBagConstraints, 0)
	jsetf_gridwidth(l_gridBagConstraints, 1)
	jsetf_fill(l_gridBagConstraints, GridBagConstraints__sget_BOTH())
	jsetf_weightx(l_gridBagConstraints, jd(0.05))
	jsetf_weighty(l_gridBagConstraints, jd(0.05))
	var l_toolJPanel int64 = ToolJPanel__new_0()
	_ = l_toolJPanel
	if (jexc != 0) {
		return 0
	}
	jm_setConstraints_2__hOO(l_gridBagLayout, l_toolJPanel, l_gridBagConstraints)
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(WorkAreaJPanel__uget_innerJPanel(this), l_toolJPanel)
	if (jexc != 0) {
		return 0
	}
	l_gridBagConstraints = GridBagConstraints__new_0()
	if (jexc != 0) {
		return 0
	}
	jsetf_gridx(l_gridBagConstraints, 1)
	jsetf_gridy(l_gridBagConstraints, 0)
	jsetf_gridwidth(l_gridBagConstraints, 6)
	jsetf_fill(l_gridBagConstraints, GridBagConstraints__sget_BOTH())
	jsetf_weightx(l_gridBagConstraints, 1)
	jsetf_weighty(l_gridBagConstraints, 1)
	jm_setConstraints_2__hOO(l_gridBagLayout, WorkAreaJPanel__uget_canvasHolderJPanel(this), l_gridBagConstraints)
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(WorkAreaJPanel__uget_innerJPanel(this), WorkAreaJPanel__uget_canvasHolderJPanel(this))
	if (jexc != 0) {
		return 0
	}
	l_gridBagConstraints = GridBagConstraints__new_0()
	if (jexc != 0) {
		return 0
	}
	jsetf_gridx(l_gridBagConstraints, 8)
	jsetf_gridy(l_gridBagConstraints, 0)
	jsetf_gridwidth(l_gridBagConstraints, GridBagConstraints__sget_REMAINDER())
	jsetf_fill(l_gridBagConstraints, GridBagConstraints__sget_BOTH())
	jsetf_weightx(l_gridBagConstraints, jd(0.1))
	jsetf_weighty(l_gridBagConstraints, jd(0.1))
	WorkAreaJPanel__uset_propertiesJPanel(this, PropertiesJPanel__new_0())
	if (jexc != 0) {
		return 0
	}
	jm_setConstraints_2__hOO(l_gridBagLayout, WorkAreaJPanel__uget_propertiesJPanel(this), l_gridBagConstraints)
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(WorkAreaJPanel__uget_innerJPanel(this), WorkAreaJPanel__uget_propertiesJPanel(this))
	if (jexc != 0) {
		return 0
	}
	MyCanvasEventService__s_addListener_1__hO(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func WorkAreaJPanel__m_getCanvasHashMap_0(this int64) int64 {
	var l_canvasJPanelHashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_canvasJPanelHashMap
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(WorkAreaJPanel__uget_canvasJPanelList(this))
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N77447 bool = true
		_ = jfirst_N77447
		for {
			if (!jfirst_N77447) {
				l_index = ji((l_index + 1))
			}
			jfirst_N77447 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_canvasJPanel int64 = jm_get_1__hI(WorkAreaJPanel__uget_canvasJPanelList(this), l_index)
			_ = l_canvasJPanel
			if (jexc != 0) {
				break
			}
			jm_put_2__hUO(l_canvasJPanelHashMap, jm_getTreeNode_0(l_canvasJPanel), Integer__new_1(l_index))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_canvasJPanelHashMap
	return 0
	return 0
}
func WorkAreaJPanel__m_play_0(this int64) int64 {
	WorkAreaJPanel__uset_isPlaying(this, 1)
	return 0
	return 0
}
func WorkAreaJPanel__m_stop_0(this int64) int64 {
	WorkAreaJPanel__uset_isPlaying(this, 0)
	return 0
	return 0
}
func WorkAreaJPanel__m_isPlaying_0(this int64) int64 {
	return WorkAreaJPanel__uget_isPlaying(this)
	return 0
	return 0
}
func WorkAreaJPanel__m_getName_0(this int64) int64 {
	return WorkAreaJPanel__uget_name(this)
	return 0
	return 0
}
func WorkAreaJPanel__m_setName_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	WorkAreaJPanel__uset_name(this, l_value)
	return 0
	return 0
}
func WorkAreaJPanel__m_disableCanvas_0(this int64) int64 {
	jm_removeAll_0(WorkAreaJPanel__uget_canvasHolderJPanel(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func WorkAreaJPanel__m_enableCanvas_0(this int64) int64 {
	jm_add_1__hO(WorkAreaJPanel__uget_canvasHolderJPanel(this), jm_getCurrentFrame_0(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func WorkAreaJPanel__m_deselect_0(this int64) int64 {
	JPanel__m_setVisible_1__hZ(this, 0)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func WorkAreaJPanel__m_select_0(this int64) int64 {
	JPanel__m_setVisible_1__hZ(this, 1)
	if (jexc != 0) {
		return 0
	}
	if jt(jb((jm_getComponentCount_0(WorkAreaJPanel__uget_canvasHolderJPanel(this)) == 1))) {
		var l_component int64 = jm_getComponent_1__hI(WorkAreaJPanel__uget_canvasHolderJPanel(this), 0)
		_ = l_component
		if (jexc != 0) {
			return 0
		}
		if jt(jb((l_component != 0))) {
			jm_repaint_0(l_component)
			if (jexc != 0) {
				return 0
			}
		}
	}
	return 0
	return 0
}
func WorkAreaJPanel__m_changeZoom_1__pI(this int64, p_factor int64) int64 {
	var l_factor int64 = p_factor
	_ = l_factor
	var l_size int64 = jm_size_0(WorkAreaJPanel__uget_canvasJPanelList(this))
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N78385 bool = true
		_ = jfirst_N78385
		for {
			if (!jfirst_N78385) {
				l_index = ji((l_index + 1))
			}
			jfirst_N78385 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_canvasJPanel int64 = jm_get_1__hI(WorkAreaJPanel__uget_canvasJPanelList(this), l_index)
			_ = l_canvasJPanel
			if (jexc != 0) {
				break
			}
			jm_setZoom_1__hI(jm_getGrid_0(l_canvasJPanel), ji((jm_getZoom_0(jm_getGrid_0(l_canvasJPanel)) + l_factor)))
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
func WorkAreaJPanel__m_getCurrentFrame_0(this int64) int64 {
	return jm_get_1__hI(WorkAreaJPanel__uget_canvasJPanelList(this), WorkAreaJPanel__uget_selectedFrame(this))
	return 0
	return 0
}
func WorkAreaJPanel__m_initDuplicate_1__pO(this int64, p_newCanvasJPanel int64) int64 {
	var l_newCanvasJPanel int64 = p_newCanvasJPanel
	_ = l_newCanvasJPanel
	if jt(jb((l_newCanvasJPanel != 0))) {
		jm_add_1__hO(WorkAreaJPanel__uget_canvasJPanelList(this), l_newCanvasJPanel)
		if (jexc != 0) {
			return 0
		}
		jm_select_1__hI(this, ji((jm_size_0(WorkAreaJPanel__uget_canvasJPanelList(this)) - 1)))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func WorkAreaJPanel__m_duplicate_1__pO(this int64, p_treeNode int64) int64 {
	var l_treeNode int64 = p_treeNode
	_ = l_treeNode
	var l_canvasJPanelHashMap int64 = jm_getCanvasHashMap_0(this)
	_ = l_canvasJPanelHashMap
	if (jexc != 0) {
		return 0
	}
	if jt(jm_containsKey_1__hO(l_canvasJPanelHashMap, l_treeNode)) {
		var l_frameInteger int64 = jm_get_1__hO(l_canvasJPanelHashMap, l_treeNode)
		_ = l_frameInteger
		if (jexc != 0) {
			return 0
		}
		var l_canvasJPanel int64 = jm_get_1__hI(WorkAreaJPanel__uget_canvasJPanelList(this), jm_intValue_0(l_frameInteger))
		_ = l_canvasJPanel
		if (jexc != 0) {
			return 0
		}
		jm_initDuplicate_1__hU(this, jm_duplicate_0(l_canvasJPanel))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func WorkAreaJPanel__m_autoRotate_2__pII(this int64, p_increments int64, p_totalAngle int64) int64 {
	var l_increments int64 = p_increments
	_ = l_increments
	var l_totalAngle int64 = p_totalAngle
	_ = l_totalAngle
	var l_incrementAngle int64 = (jidiv(l_totalAngle, l_increments))
	_ = l_incrementAngle
	{
		var l_index int64 = 1
		_ = l_index
		var jfirst_N79237 bool = true
		_ = jfirst_N79237
		for {
			if (!jfirst_N79237) {
				l_index = ji((l_index + 1))
			}
			jfirst_N79237 = false
			if (!jt(jb((l_index < l_increments)))) {
				break
			}
			var l_canvasJPanel int64 = jm_getCurrentFrame_0(this)
			_ = l_canvasJPanel
			if (jexc != 0) {
				break
			}
			var l_newCanvasJPanel int64 = jm_duplicate_0(l_canvasJPanel)
			_ = l_newCanvasJPanel
			if (jexc != 0) {
				break
			}
			jm_setAngle_1__hI(l_newCanvasJPanel, ji((l_incrementAngle * l_index)))
			if (jexc != 0) {
				break
			}
			jm_initDuplicate_1__hO(this, l_newCanvasJPanel)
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
func WorkAreaJPanel__m_explodeAll_0(this int64) int64 {
	var l_canvasJPanel int64 = jm_getCurrentFrame_0(this)
	_ = l_canvasJPanel
	if (jexc != 0) {
		return 0
	}
	jm_explodeAll_0(l_canvasJPanel)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func WorkAreaJPanel__m_autoExplode_2__pII(this int64, p_numberOfFrames int64, p_explodeType int64) int64 {
	var l_numberOfFrames int64 = p_numberOfFrames
	_ = l_numberOfFrames
	var l_explodeType int64 = p_explodeType
	_ = l_explodeType
	{
		var l_index int64 = 1
		_ = l_index
		var jfirst_N79638 bool = true
		_ = jfirst_N79638
		for {
			if (!jfirst_N79638) {
				l_index = ji((l_index + 1))
			}
			jfirst_N79638 = false
			if (!jt(jb((l_index < l_numberOfFrames)))) {
				break
			}
			var l_canvasJPanel int64 = jm_getCurrentFrame_0(this)
			_ = l_canvasJPanel
			if (jexc != 0) {
				break
			}
			var l_newCanvasJPanel int64 = jm_duplicate_0(l_canvasJPanel)
			_ = l_newCanvasJPanel
			if (jexc != 0) {
				break
			}
			jm_explode_2__hII(l_newCanvasJPanel, ji((l_index + 1)), l_explodeType)
			if (jexc != 0) {
				break
			}
			jm_initDuplicate_1__hO(this, l_newCanvasJPanel)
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
func WorkAreaJPanel__m_autoMirror_0(this int64) int64 {
	var l_canvasJPanel int64 = jm_getCurrentFrame_0(this)
	_ = l_canvasJPanel
	if (jexc != 0) {
		return 0
	}
	var l_newCanvasJPanel int64 = jm_duplicate_0(l_canvasJPanel)
	_ = l_newCanvasJPanel
	if (jexc != 0) {
		return 0
	}
	jm_mirror_0(l_newCanvasJPanel)
	if (jexc != 0) {
		return 0
	}
	jm_initDuplicate_1__hO(this, l_newCanvasJPanel)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func WorkAreaJPanel__m_select_1__pI(this int64, p_index int64) int64 {
	var l_index int64 = p_index
	_ = l_index
	if jt(jb((l_index < jm_size_0(WorkAreaJPanel__uget_canvasJPanelList(this))))) {
		var l_canvasJPanel int64 = jm_get_1__hI(WorkAreaJPanel__uget_canvasJPanelList(this), l_index)
		_ = l_canvasJPanel
		if (jexc != 0) {
			return 0
		}
		if jt(jb((l_canvasJPanel != 0))) {
			jm_removeAll_0(WorkAreaJPanel__uget_canvasHolderJPanel(this))
			if (jexc != 0) {
				return 0
			}
			jm_add_1__hO(WorkAreaJPanel__uget_canvasHolderJPanel(this), l_canvasJPanel)
			if (jexc != 0) {
				return 0
			}
			WorkAreaJPanel__uset_selectedFrame(this, l_index)
			jm_changed_0(l_canvasJPanel)
			if (jexc != 0) {
				return 0
			}
			jm_repaint_0(WorkAreaJPanel__uget_canvasHolderJPanel(this))
			if (jexc != 0) {
				return 0
			}
			jm_repaint_0(l_canvasJPanel)
			if (jexc != 0) {
				return 0
			}
		}
	}
	return 0
	return 0
}
func WorkAreaJPanel__m_select_1__pO(this int64, p_treeNode int64) int64 {
	var l_treeNode int64 = p_treeNode
	_ = l_treeNode
	var l_canvasJPanelHashMap int64 = jm_getCanvasHashMap_0(this)
	_ = l_canvasJPanelHashMap
	if (jexc != 0) {
		return 0
	}
	var l_frameInteger int64 = jm_get_1__hO(l_canvasJPanelHashMap, l_treeNode)
	_ = l_frameInteger
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_frameInteger != 0))) {
		jm_select_1__hI(this, jm_intValue_0(l_frameInteger))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func WorkAreaJPanel__s_getDocument_0() int64 {
	WorkAreaJPanel__clinit()
	return WorkAreaJPanel__sget_document()
	return 0
	return 0
}
func WorkAreaJPanel__m_toDocument_0(this int64) int64 {
	WorkAreaJPanel__sset_document(jm_createDocument_0(DomHelper__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	var l_workAreaNode int64 = jm_createElement_1__hS(WorkAreaJPanel__sget_document(), WorkAreaDom__sget_WORKAREA())
	_ = l_workAreaNode
	if (jexc != 0) {
		return 0
	}
	var l_nameNode int64 = jm_createElement_1__hS(WorkAreaJPanel__sget_document(), WorkAreaDom__sget_NAME())
	_ = l_nameNode
	if (jexc != 0) {
		return 0
	}
	var l_nameTextNode int64 = jm_createTextNode_1__hS(WorkAreaJPanel__sget_document(), WorkAreaJPanel__uget_name(this))
	_ = l_nameTextNode
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hO(l_nameNode, l_nameTextNode)
	if (jexc != 0) {
		return 0
	}
	var l_framesNode int64 = jm_createElement_1__hS(WorkAreaJPanel__sget_document(), WorkAreaDom__sget_FRAMES())
	_ = l_framesNode
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(WorkAreaJPanel__uget_canvasJPanelList(this))
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N81123 bool = true
		_ = jfirst_N81123
		for {
			if (!jfirst_N81123) {
				l_index = ji((l_index + 1))
			}
			jfirst_N81123 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_canvasJPanel int64 = jm_get_1__hI(WorkAreaJPanel__uget_canvasJPanelList(this), l_index)
			_ = l_canvasJPanel
			if (jexc != 0) {
				break
			}
			jm_appendChild_1__hU(l_framesNode, jm_toDom_0(l_canvasJPanel))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hO(l_workAreaNode, l_nameNode)
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hO(l_workAreaNode, l_framesNode)
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hO(WorkAreaJPanel__sget_document(), l_workAreaNode)
	if (jexc != 0) {
		return 0
	}
	return WorkAreaJPanel__uget_document(this)
	return 0
	return 0
}
func WorkAreaJPanel__m_initComponents_0(this int64) int64 {
	WorkAreaJPanel__uset_innerJPanel(this, JPanel__new_0())
	if (jexc != 0) {
		return 0
	}
	WorkAreaJPanel__u_setLayout_1__hO(this, GridLayout__new_2(1, 1))
	if (jexc != 0) {
		return 0
	}
	jm_addKeyListener_1__hO(WorkAreaJPanel__uget_innerJPanel(this), WorkAreaJPanel_1__new_1(this))
	if (jexc != 0) {
		return 0
	}
	WorkAreaJPanel__u_add_1__hO(this, WorkAreaJPanel__uget_innerJPanel(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func WorkAreaJPanel__m_innerJPanelKeyReleased_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	jm_setStatus_1__hS(StatusFactory__s_getInstance_0(), jr_literal(&jls_b1a14eb0f789, "Key Pressed1"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func WorkAreaJPanel__m_innerJPanelKeyPressed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	jm_setStatus_1__hS(StatusFactory__s_getInstance_0(), jr_literal(&jls_44478b201b86, "Key Pressed2"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func WorkAreaJPanel__m_innerJPanelKeyTyped_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	jm_setStatus_1__hS(StatusFactory__s_getInstance_0(), jr_literal(&jls_81c5943e1f10, "Key Pressed3"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func WorkAreaJPanel__m_keyPressed_1__pO(this int64, p_keyEvent int64) int64 {
	var l_keyEvent int64 = p_keyEvent
	_ = l_keyEvent
	jm_keyPressed_1__hO(jm_getCurrentFrame_0(this), l_keyEvent)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func WorkAreaJPanel__m_keyReleased_1__pO(this int64, p_keyEvent int64) int64 {
	var l_keyEvent int64 = p_keyEvent
	_ = l_keyEvent
	return 0
	return 0
}
func WorkAreaJPanel__m_keyTyped_1__pO(this int64, p_keyEvent int64) int64 {
	var l_keyEvent int64 = p_keyEvent
	_ = l_keyEvent
	return 0
	return 0
}
func WorkAreaJPanel__m_delete_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	var l_canvasJPanelHashMap int64 = jm_getCanvasHashMap_0(this)
	_ = l_canvasJPanelHashMap
	if (jexc != 0) {
		return 0
	}
	if jt(jm_containsKey_1__hU(l_canvasJPanelHashMap, jm_getTreeNode_0(l_evt))) {
		jm_removeAll_0(WorkAreaJPanel__uget_canvasHolderJPanel(this))
		if (jexc != 0) {
			return 0
		}
		var l_frameInt int64 = jm_get_1__hU(l_canvasJPanelHashMap, jm_getTreeNode_0(l_evt))
		_ = l_frameInt
		if (jexc != 0) {
			return 0
		}
		jm_removeAt_1(WorkAreaJPanel__uget_canvasJPanelList(this), jm_intValue_0(l_frameInt))
		if (jexc != 0) {
			return 0
		}
		jm_select_1__hI(this, jm_intValue_0(l_frameInt))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func WorkAreaJPanel__m_duplicate_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	jm_duplicate_1__hU(this, jm_getTreeNode_0(l_evt))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func WorkAreaJPanel__m_select_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	jm_select_1__hU(this, jm_getTreeNode_0(l_evt))
	if (jexc != 0) {
		return 0
	}
	jm_setStatus_1__hS(StatusFactory__s_getInstance_0(), jr_literal(&jls_39018838a016, "Frame Selected"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func WorkAreaJPanel__m_rotate_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	var l_canvasJPanelHashMap int64 = jm_getCanvasHashMap_0(this)
	_ = l_canvasJPanelHashMap
	if (jexc != 0) {
		return 0
	}
	var l_treeNode int64 = jm_getTreeNode_0(l_evt)
	_ = l_treeNode
	if (jexc != 0) {
		return 0
	}
	var l_frameInt int64 = jm_get_1__hU(l_canvasJPanelHashMap, jm_getTreeNode_0(l_evt))
	_ = l_frameInt
	if (jexc != 0) {
		return 0
	}
	var l_canvasJPanel int64 = jm_get_1__hI(WorkAreaJPanel__uget_canvasJPanelList(this), jm_intValue_0(l_frameInt))
	_ = l_canvasJPanel
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_canvasJPanel != 0))) {
		jm_addAngle_1__hD(l_canvasJPanel, jm_getAngle_0(l_evt))
		if (jexc != 0) {
			return 0
		}
		jm_select_1__hI(this, jm_intValue_0(l_frameInt))
		if (jexc != 0) {
			return 0
		}
	}
	jm_setStatus_1__hS(StatusFactory__s_getInstance_0(), jr_literal(&jls_c411a540de7c, "Canvas Rotated"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func WorkAreaJPanel__m_explode_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	jm_explodeAll_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func WorkAreaJPanel__m_autoExplode_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	jm_autoExplode_2__hII(this, 10, 0)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func WorkAreaJPanel__m_center_0(this int64) int64 {
	var l_canvasJPanel int64 = jm_getCurrentFrame_0(this)
	_ = l_canvasJPanel
	if (jexc != 0) {
		return 0
	}
	jm_center_0(l_canvasJPanel)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func WorkAreaJPanel__m_center_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	jm_center_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func WorkAreaJPanel__m_run_0(this int64) int64 {
	for {
		for jt(1) {
			if jt(jm_isPlaying_0(this)) {
				var l_size int64 = jm_size_0(WorkAreaJPanel__uget_canvasJPanelList(this))
				_ = l_size
				if (jexc != 0) {
					break
				}
				{
					var l_index int64 = 0
					_ = l_index
					var jfirst_N83661 bool = true
					_ = jfirst_N83661
					for {
						if (!jfirst_N83661) {
							l_index = ji((l_index + 1))
						}
						jfirst_N83661 = false
						if (!jt(jb((l_index < l_size)))) {
							break
						}
						if jt(jnot(jm_isPlaying_0(this))) {
							break
						}
						jm_select_1__hI(this, l_index)
						if (jexc != 0) {
							break
						}
						Thread__s_sleep_1__hI(100)
						if (jexc != 0) {
							break
						}
					}
				}
				if (jexc != 0) {
					break
				}
			} else {
				Thread__s_sleep_1__hI(500)
				if (jexc != 0) {
					break
				}
			}
			Thread__s_sleep_1__hI(250)
			if (jexc != 0) {
				break
			}
		}
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
// jclass WorkAreaJPanel_1 extends KeyAdapter
// jfield WorkAreaJPanel_1 jouter
// jouter WorkAreaJPanel_1 WorkAreaJPanel
func WorkAreaJPanel_1__clinit() int64 {
	return 0
	return 0
}
func WorkAreaJPanel_1__initFields(this int64) int64 {
	return 0
	return 0
}
func WorkAreaJPanel_1__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_WorkAreaJPanel_1, jsize_WorkAreaJPanel_1)
	_ = this
	WorkAreaJPanel_1__uset_jouter(this, p_jouter)
	KeyAdapter__init_0(this)
	if (jexc != 0) {
		return 0
	}
	WorkAreaJPanel_1__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func WorkAreaJPanel_1__m_keyTyped_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	WorkAreaJPanel_1__u_innerJPanelKeyTyped_1__hU(this, l_evt)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func WorkAreaJPanel_1__m_keyPressed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	WorkAreaJPanel_1__u_innerJPanelKeyPressed_1__hU(this, l_evt)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func WorkAreaJPanel_1__m_keyReleased_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	WorkAreaJPanel_1__u_innerJPanelKeyReleased_1__hU(this, l_evt)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_45ba6e281b1f int64 = 0
var jls_a2a6846f990a int64 = 0
var jls_b1a14eb0f789 int64 = 0
var jls_44478b201b86 int64 = 0
var jls_81c5943e1f10 int64 = 0
var jls_39018838a016 int64 = 0
var jls_c411a540de7c int64 = 0

