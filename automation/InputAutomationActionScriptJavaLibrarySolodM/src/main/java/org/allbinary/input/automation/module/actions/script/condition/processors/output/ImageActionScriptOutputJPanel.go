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
// jpackage org.allbinary.input.automation.module.actions.script.condition.processors.output
// jclass ImageActionScriptOutputJPanel extends JPanel
// jfield ImageActionScriptOutputJPanel logUtil commonStrings capturedImageActionScriptOutputInterface capturedImageActionJButton capturedImageActionJDialog displayJCheckBox itemTypesJList jLabel1 jScrollPane1 okJButton saveJCheckBox titleJLabel
var ImageActionScriptOutputJPanel__sinit int64 = 0
func ImageActionScriptOutputJPanel__clinit() int64 {
	if (ImageActionScriptOutputJPanel__sinit != 0) {
		return 0
	}
	ImageActionScriptOutputJPanel__sinit = 1
	JPanel__clinit()
	return 0
	return 0
}
func ImageActionScriptOutputJPanel__initFields(this int64) int64 {
	ImageActionScriptOutputJPanel__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	ImageActionScriptOutputJPanel__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ImageActionScriptOutputJPanel__init_1(this int64, p_capturedImageActionScriptOutputInterface int64) int64 {
	var l_capturedImageActionScriptOutputInterface int64 = p_capturedImageActionScriptOutputInterface
	_ = l_capturedImageActionScriptOutputInterface
	JPanel__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ImageActionScriptOutputJPanel__initFields(this)
	jm_putF_3__hSOS(ImageActionScriptOutputJPanel__uget_logUtil(this), jgetf_START(ImageActionScriptOutputJPanel__uget_commonStrings(this)), this, jgetf_CONSTRUCTOR(ImageActionScriptOutputJPanel__uget_commonStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_initComponents_0(this)
	if (jexc != 0) {
		return 0
	}
	ImageActionScriptOutputJPanel__uset_capturedImageActionScriptOutputInterface(this, l_capturedImageActionScriptOutputInterface)
	jm_set_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ImageActionScriptOutputJPanel__new_1(p_capturedImageActionScriptOutputInterface int64) int64 {
	ImageActionScriptOutputJPanel__clinit()
	var this int64 = jnew(jcid_ImageActionScriptOutputJPanel, jsize_ImageActionScriptOutputJPanel)
	_ = this
	ImageActionScriptOutputJPanel__init_1(this, p_capturedImageActionScriptOutputInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ImageActionScriptOutputJPanel__m_set_0(this int64) int64 {
	jm_setImageTypeJlistModel_0(this)
	if (jexc != 0) {
		return 0
	}
	var l_imageTypes int64 = jm_getImageTypes_0(ImageActionScriptOutputJPanel__uget_capturedImageActionScriptOutputInterface(this))
	_ = l_imageTypes
	if (jexc != 0) {
		return 0
	}
	var l_vector int64 = jm_getVector_0(l_imageTypes)
	_ = l_vector
	if (jexc != 0) {
		return 0
	}
	var l_selectedArray int64 = jr_newArray(jm_size_0(l_vector))
	_ = l_selectedArray
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_vector)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N69214 bool = true
		_ = jfirst_N69214
		for {
			if (!jfirst_N69214) {
				l_index = ji((l_index + 1))
			}
			jfirst_N69214 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_imageType int64 = jm_get_1__hI(l_vector, l_index)
			_ = l_imageType
			if (jexc != 0) {
				break
			}
			jr_aset(l_selectedArray, jr_postinc(&l_index), jm_getIndex_0(l_imageType))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	jm_setSelectedIndices_1__hA(ImageActionScriptOutputJPanel__uget_itemTypesJList(this), l_selectedArray)
	if (jexc != 0) {
		return 0
	}
	if jt(jm_isSaved_0(ImageActionScriptOutputJPanel__uget_capturedImageActionScriptOutputInterface(this))) {
		jm_setSelected_1__hZ(ImageActionScriptOutputJPanel__uget_saveJCheckBox(this), 1)
		if (jexc != 0) {
			return 0
		}
	}
	if jt(jm_isSaved_0(ImageActionScriptOutputJPanel__uget_capturedImageActionScriptOutputInterface(this))) {
		jm_setSelected_1__hZ(ImageActionScriptOutputJPanel__uget_displayJCheckBox(this), 1)
		if (jexc != 0) {
			return 0
		}
	}
	jm_log_0(ImageActionScriptOutputJPanel__uget_capturedImageActionScriptOutputInterface(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ImageActionScriptOutputJPanel__m_update_0(this int64) int64 {
	var l_anyType int64 = jm_getSelectedValues_0(ImageActionScriptOutputJPanel__uget_itemTypesJList(this))
	_ = l_anyType
	if (jexc != 0) {
		return 0
	}
	var l_imageTypes int64 = ImageTypes__s_valueOf_1__hA(l_anyType)
	_ = l_imageTypes
	if (jexc != 0) {
		return 0
	}
	jm_setImageTypes_1__hO(ImageActionScriptOutputJPanel__uget_capturedImageActionScriptOutputInterface(this), l_imageTypes)
	if (jexc != 0) {
		return 0
	}
	if jt(jm_isSelected_0(ImageActionScriptOutputJPanel__uget_saveJCheckBox(this))) {
		jm_setSaved_1__hZ(ImageActionScriptOutputJPanel__uget_capturedImageActionScriptOutputInterface(this), 1)
		if (jexc != 0) {
			return 0
		}
	} else {
		jm_setSaved_1__hZ(ImageActionScriptOutputJPanel__uget_capturedImageActionScriptOutputInterface(this), 0)
		if (jexc != 0) {
			return 0
		}
	}
	if jt(jm_isSelected_0(ImageActionScriptOutputJPanel__uget_displayJCheckBox(this))) {
		jm_setDisplay_1__hZ(ImageActionScriptOutputJPanel__uget_capturedImageActionScriptOutputInterface(this), 1)
		if (jexc != 0) {
			return 0
		}
	} else {
		jm_setDisplay_1__hZ(ImageActionScriptOutputJPanel__uget_capturedImageActionScriptOutputInterface(this), 0)
		if (jexc != 0) {
			return 0
		}
	}
	jm_log_0(ImageActionScriptOutputJPanel__uget_capturedImageActionScriptOutputInterface(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ImageActionScriptOutputJPanel__m_setImageTypeJlistModel_0(this int64) int64 {
	var l_defaultListModel int64 = DefaultListModel__new_0()
	_ = l_defaultListModel
	if (jexc != 0) {
		return 0
	}
	var l_vector int64 = InputImageType__s_getAllAsVector_0()
	_ = l_vector
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_vector)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N70115 bool = true
		_ = jfirst_N70115
		for {
			if (!jfirst_N70115) {
				l_index = ji((l_index + 1))
			}
			jfirst_N70115 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_imageType int64 = jm_get_1__hI(l_vector, l_index)
			_ = l_imageType
			if (jexc != 0) {
				break
			}
			jm_addElement_1__hS(l_defaultListModel, jm_getName_0(l_imageType))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	jm_setModel_1__hO(ImageActionScriptOutputJPanel__uget_itemTypesJList(this), l_defaultListModel)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ImageActionScriptOutputJPanel__m_getCapturedImageActionJDialog_0(this int64) int64 {
	return ImageActionScriptOutputJPanel__uget_capturedImageActionJDialog(this)
	return 0
	return 0
}
func ImageActionScriptOutputJPanel__m_setCapturedImageActionJDialog_1__pO(this int64, p_capturedImageActionJDialog int64) int64 {
	var l_capturedImageActionJDialog int64 = p_capturedImageActionJDialog
	_ = l_capturedImageActionJDialog
	ImageActionScriptOutputJPanel__uset_capturedImageActionJDialog(this, l_capturedImageActionJDialog)
	return 0
	return 0
}
func ImageActionScriptOutputJPanel__m_initComponents_0(this int64) int64 {
	ImageActionScriptOutputJPanel__uset_capturedImageActionJDialog(this, JDialog__new_0())
	if (jexc != 0) {
		return 0
	}
	ImageActionScriptOutputJPanel__uset_titleJLabel(this, JLabel__new_0())
	if (jexc != 0) {
		return 0
	}
	ImageActionScriptOutputJPanel__uset_okJButton(this, JButton__new_0())
	if (jexc != 0) {
		return 0
	}
	ImageActionScriptOutputJPanel__uset_saveJCheckBox(this, JCheckBox__new_0())
	if (jexc != 0) {
		return 0
	}
	ImageActionScriptOutputJPanel__uset_displayJCheckBox(this, JCheckBox__new_0())
	if (jexc != 0) {
		return 0
	}
	ImageActionScriptOutputJPanel__uset_jScrollPane1(this, JScrollPane__new_0())
	if (jexc != 0) {
		return 0
	}
	ImageActionScriptOutputJPanel__uset_itemTypesJList(this, JList__new_0())
	if (jexc != 0) {
		return 0
	}
	ImageActionScriptOutputJPanel__uset_capturedImageActionJButton(this, JButton__new_0())
	if (jexc != 0) {
		return 0
	}
	ImageActionScriptOutputJPanel__uset_jLabel1(this, JLabel__new_0())
	if (jexc != 0) {
		return 0
	}
	jm_setMinimumSize_1__hO(ImageActionScriptOutputJPanel__uget_capturedImageActionJDialog(this), Dimension__new_2(250, 250))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(ImageActionScriptOutputJPanel__uget_titleJLabel(this), jr_literal(&jls_e642fa519b7e, "Image Output Options"))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(ImageActionScriptOutputJPanel__uget_okJButton(this), jr_literal(&jls_5b3abf9c1aa7, "OK"))
	if (jexc != 0) {
		return 0
	}
	jm_addActionListener_1__hO(ImageActionScriptOutputJPanel__uget_okJButton(this), ImageActionScriptOutputJPanel_1__new_1(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(ImageActionScriptOutputJPanel__uget_saveJCheckBox(this), jr_literal(&jls_b7970b9ed22a, "Save To File"))
	if (jexc != 0) {
		return 0
	}
	jm_setBorder_1__hU(ImageActionScriptOutputJPanel__uget_saveJCheckBox(this), BorderFactory__s_createEmptyBorder_4__hIIII(0, 0, 0, 0))
	if (jexc != 0) {
		return 0
	}
	jm_setMargin_1__hO(ImageActionScriptOutputJPanel__uget_saveJCheckBox(this), Insets__new_4(0, 0, 0, 0))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(ImageActionScriptOutputJPanel__uget_displayJCheckBox(this), jr_literal(&jls_8c6be0555f06, "Display"))
	if (jexc != 0) {
		return 0
	}
	jm_setBorder_1__hU(ImageActionScriptOutputJPanel__uget_displayJCheckBox(this), BorderFactory__s_createEmptyBorder_4__hIIII(0, 0, 0, 0))
	if (jexc != 0) {
		return 0
	}
	jm_setMargin_1__hO(ImageActionScriptOutputJPanel__uget_displayJCheckBox(this), Insets__new_4(0, 0, 0, 0))
	if (jexc != 0) {
		return 0
	}
	jm_addActionListener_1__hO(ImageActionScriptOutputJPanel__uget_displayJCheckBox(this), ImageActionScriptOutputJPanel_2__new_1(this))
	if (jexc != 0) {
		return 0
	}
	jm_setModel_1__hO(ImageActionScriptOutputJPanel__uget_itemTypesJList(this), ImageActionScriptOutputJPanel_3__new_1(this))
	if (jexc != 0) {
		return 0
	}
	jm_setViewportView_1__hO(ImageActionScriptOutputJPanel__uget_jScrollPane1(this), ImageActionScriptOutputJPanel__uget_itemTypesJList(this))
	if (jexc != 0) {
		return 0
	}
	var l_capturedImageActionJDialogLayout int64 = GroupLayout__new_1(jm_getContentPane_0(ImageActionScriptOutputJPanel__uget_capturedImageActionJDialog(this)))
	_ = l_capturedImageActionJDialogLayout
	if (jexc != 0) {
		return 0
	}
	jm_setLayout_1__hO(jm_getContentPane_0(ImageActionScriptOutputJPanel__uget_capturedImageActionJDialog(this)), l_capturedImageActionJDialogLayout)
	if (jexc != 0) {
		return 0
	}
	jm_setHorizontalGroup_1__hU(l_capturedImageActionJDialogLayout, jm_addGroup_1__hU(jm_createParallelGroup_1__hU(l_capturedImageActionJDialogLayout, jgetf_LEADING(GroupLayout__sget_Alignment())), jm_addContainerGap_0(jm_addGroup_1__hU(jm_createSequentialGroup_0(l_capturedImageActionJDialogLayout), jm_addGroup_1__hU(jm_addGroup_1__hU(jm_addGroup_1__hU(jm_createParallelGroup_1__hU(l_capturedImageActionJDialogLayout, jgetf_LEADING(GroupLayout__sget_Alignment())), jm_addComponent_1__hO(jm_addGap_3__hIII(jm_createSequentialGroup_0(l_capturedImageActionJDialogLayout), 61, 61, 61), ImageActionScriptOutputJPanel__uget_titleJLabel(this))), jm_addGroup_1__hU(jm_addContainerGap_0(jm_createSequentialGroup_0(l_capturedImageActionJDialogLayout)), jm_addGroup_1__hU(jm_addGroup_1__hU(jm_createParallelGroup_1__hU(l_capturedImageActionJDialogLayout, jgetf_LEADING(GroupLayout__sget_Alignment())), jm_addComponent_2__hOU(jm_addComponent_1__hO(jm_createParallelGroup_1__hU(l_capturedImageActionJDialogLayout, jgetf_LEADING(GroupLayout__sget_Alignment())), ImageActionScriptOutputJPanel__uget_displayJCheckBox(this)), ImageActionScriptOutputJPanel__uget_saveJCheckBox(this), jgetf_TRAILING(GroupLayout__sget_Alignment()))), jm_addComponent_1__hO(jm_addGap_3__hIII(jm_createSequentialGroup_0(l_capturedImageActionJDialogLayout), 84, 84, 84), ImageActionScriptOutputJPanel__uget_okJButton(this))))), jm_addComponent_4__hOUII(jm_addContainerGap_0(jm_createSequentialGroup_0(l_capturedImageActionJDialogLayout)), ImageActionScriptOutputJPanel__uget_jScrollPane1(this), GroupLayout__sget_DEFAULT_SIZE(), 216, Short__sget_MAX_VALUE()))))))
	if (jexc != 0) {
		return 0
	}
	jm_setVerticalGroup_1__hU(l_capturedImageActionJDialogLayout, jm_addGroup_1__hU(jm_createParallelGroup_1__hU(l_capturedImageActionJDialogLayout, jgetf_LEADING(GroupLayout__sget_Alignment())), jm_addContainerGap_0(jm_addComponent_1__hO(jm_addGap_3__hIII(jm_addComponent_1__hO(jm_addPreferredGap_1__hU(jm_addComponent_1__hO(jm_addPreferredGap_1__hU(jm_addComponent_4__hOUII(jm_addGap_3__hIII(jm_addComponent_1__hO(jm_createSequentialGroup_0(l_capturedImageActionJDialogLayout), ImageActionScriptOutputJPanel__uget_titleJLabel(this)), 5, 5, 5), ImageActionScriptOutputJPanel__uget_jScrollPane1(this), GroupLayout__sget_DEFAULT_SIZE(), 105, Short__sget_MAX_VALUE()), jgetf_RELATED(LayoutStyle__sget_ComponentPlacement())), ImageActionScriptOutputJPanel__uget_saveJCheckBox(this)), jgetf_RELATED(LayoutStyle__sget_ComponentPlacement())), ImageActionScriptOutputJPanel__uget_displayJCheckBox(this)), 9, 9, 9), ImageActionScriptOutputJPanel__uget_okJButton(this)))))
	if (jexc != 0) {
		return 0
	}
	ImageActionScriptOutputJPanel__u_setMinimumSize_1__hO(this, Dimension__new_2(100, 0))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(ImageActionScriptOutputJPanel__uget_capturedImageActionJButton(this), jr_literal(&jls_1d25946a96dc, "Edit"))
	if (jexc != 0) {
		return 0
	}
	jm_addActionListener_1__hO(ImageActionScriptOutputJPanel__uget_capturedImageActionJButton(this), ImageActionScriptOutputJPanel_4__new_1(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(ImageActionScriptOutputJPanel__uget_jLabel1(this), jr_literal(&jls_c03ad152322a, "Capture Image:"))
	if (jexc != 0) {
		return 0
	}
	var l_layout int64 = GroupLayout__new_1(this)
	_ = l_layout
	if (jexc != 0) {
		return 0
	}
	jm_setLayout_1__hO(this, l_layout)
	if (jexc != 0) {
		return 0
	}
	jm_setHorizontalGroup_1__hU(l_layout, jm_addGroup_1__hU(jm_createParallelGroup_1__hU(l_layout, jgetf_LEADING(GroupLayout__sget_Alignment())), jm_addComponent_1__hO(jm_addPreferredGap_3__hUUI(jm_addComponent_1__hO(jm_createSequentialGroup_0(l_layout), ImageActionScriptOutputJPanel__uget_jLabel1(this)), jgetf_RELATED(LayoutStyle__sget_ComponentPlacement()), GroupLayout__sget_DEFAULT_SIZE(), Short__sget_MAX_VALUE()), ImageActionScriptOutputJPanel__uget_capturedImageActionJButton(this))))
	if (jexc != 0) {
		return 0
	}
	jm_setVerticalGroup_1__hU(l_layout, jm_addGroup_1__hU(jm_createParallelGroup_1__hU(l_layout, jgetf_LEADING(GroupLayout__sget_Alignment())), jm_addComponent_1__hO(jm_addComponent_1__hO(jm_createParallelGroup_1__hU(l_layout, jgetf_BASELINE(GroupLayout__sget_Alignment())), ImageActionScriptOutputJPanel__uget_jLabel1(this)), ImageActionScriptOutputJPanel__uget_capturedImageActionJButton(this))))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ImageActionScriptOutputJPanel__m_displayJCheckBoxActionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	return 0
	return 0
}
func ImageActionScriptOutputJPanel__m_okJButtonActionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	jm_update_0(this)
	if (jexc != 0) {
		return 0
	}
	jm_setVisible_1__hZ(jm_getCapturedImageActionJDialog_0(this), 0)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ImageActionScriptOutputJPanel__m_capturedImageActionJButtonActionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	jm_setVisible_1__hZ(jm_getCapturedImageActionJDialog_0(this), 1)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
// jclass ImageActionScriptOutputJPanel_1 extends ActionListener
// jfield ImageActionScriptOutputJPanel_1 jouter
// jouter ImageActionScriptOutputJPanel_1 ImageActionScriptOutputJPanel
func ImageActionScriptOutputJPanel_1__clinit() int64 {
	return 0
	return 0
}
func ImageActionScriptOutputJPanel_1__initFields(this int64) int64 {
	return 0
	return 0
}
func ImageActionScriptOutputJPanel_1__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_ImageActionScriptOutputJPanel_1, jsize_ImageActionScriptOutputJPanel_1)
	_ = this
	ImageActionScriptOutputJPanel_1__uset_jouter(this, p_jouter)
	ActionListener__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ImageActionScriptOutputJPanel_1__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ImageActionScriptOutputJPanel_1__m_actionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	ImageActionScriptOutputJPanel_1__u_okJButtonActionPerformed_1__hU(this, l_evt)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
// jclass ImageActionScriptOutputJPanel_2 extends ActionListener
// jfield ImageActionScriptOutputJPanel_2 jouter
// jouter ImageActionScriptOutputJPanel_2 ImageActionScriptOutputJPanel
func ImageActionScriptOutputJPanel_2__clinit() int64 {
	return 0
	return 0
}
func ImageActionScriptOutputJPanel_2__initFields(this int64) int64 {
	return 0
	return 0
}
func ImageActionScriptOutputJPanel_2__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_ImageActionScriptOutputJPanel_2, jsize_ImageActionScriptOutputJPanel_2)
	_ = this
	ImageActionScriptOutputJPanel_2__uset_jouter(this, p_jouter)
	ActionListener__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ImageActionScriptOutputJPanel_2__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ImageActionScriptOutputJPanel_2__m_actionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	ImageActionScriptOutputJPanel_2__u_displayJCheckBoxActionPerformed_1__hU(this, l_evt)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
// jclass ImageActionScriptOutputJPanel_3 extends AbstractListModel
// jfield ImageActionScriptOutputJPanel_3 jouter strings
// jouter ImageActionScriptOutputJPanel_3 ImageActionScriptOutputJPanel
func ImageActionScriptOutputJPanel_3__clinit() int64 {
	return 0
	return 0
}
func ImageActionScriptOutputJPanel_3__initFields(this int64) int64 {
	ImageActionScriptOutputJPanel_3__uset_strings(this, jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_newArray(5), 0, jr_literal(&jls_14a47f0fc814, "Item 1")), 1, jr_literal(&jls_a1151c9c2265, "Item 2")), 2, jr_literal(&jls_6fb912f9c1da, "Item 3")), 3, jr_literal(&jls_2ef46cec2c79, "Item 4")), 4, jr_literal(&jls_208b488b672b, "Item 5")))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ImageActionScriptOutputJPanel_3__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_ImageActionScriptOutputJPanel_3, jsize_ImageActionScriptOutputJPanel_3)
	_ = this
	ImageActionScriptOutputJPanel_3__uset_jouter(this, p_jouter)
	AbstractListModel__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ImageActionScriptOutputJPanel_3__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ImageActionScriptOutputJPanel_3__m_getSize_0(this int64) int64 {
	return jr_alen(l_strings)
	return 0
	return 0
}
func ImageActionScriptOutputJPanel_3__m_getElementAt_1__pI(this int64, p_i int64) int64 {
	var l_i int64 = p_i
	_ = l_i
	return jr_aget(l_strings, l_i)
	return 0
	return 0
}
// jclass ImageActionScriptOutputJPanel_4 extends ActionListener
// jfield ImageActionScriptOutputJPanel_4 jouter
// jouter ImageActionScriptOutputJPanel_4 ImageActionScriptOutputJPanel
func ImageActionScriptOutputJPanel_4__clinit() int64 {
	return 0
	return 0
}
func ImageActionScriptOutputJPanel_4__initFields(this int64) int64 {
	return 0
	return 0
}
func ImageActionScriptOutputJPanel_4__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_ImageActionScriptOutputJPanel_4, jsize_ImageActionScriptOutputJPanel_4)
	_ = this
	ImageActionScriptOutputJPanel_4__uset_jouter(this, p_jouter)
	ActionListener__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ImageActionScriptOutputJPanel_4__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ImageActionScriptOutputJPanel_4__m_actionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	ImageActionScriptOutputJPanel_4__u_capturedImageActionJButtonActionPerformed_1__hU(this, l_evt)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_e642fa519b7e int64 = 0
var jls_5b3abf9c1aa7 int64 = 0
var jls_b7970b9ed22a int64 = 0
var jls_8c6be0555f06 int64 = 0
var jls_1d25946a96dc int64 = 0
var jls_c03ad152322a int64 = 0
var jls_14a47f0fc814 int64 = 0
var jls_a1151c9c2265 int64 = 0
var jls_6fb912f9c1da int64 = 0
var jls_2ef46cec2c79 int64 = 0
var jls_208b488b672b int64 = 0

