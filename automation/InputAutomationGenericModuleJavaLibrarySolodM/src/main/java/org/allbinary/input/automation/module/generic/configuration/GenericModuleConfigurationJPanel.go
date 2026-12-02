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
// jpackage org.allbinary.input.automation.module.generic.configuration
// jclass GenericModuleConfigurationJPanel extends JPanel implements GenericModuleConfigurationInterface
// jfield GenericModuleConfigurationJPanel logUtil stringUtil commonStrings genericProfiles selectedGenericProfile blankGenericProfileActionsJPanel buttonGroup2 captureComparisonJCheckBox captureMotionAnalysisJCheckBox deleteProfileJButton genericJTabbedPane genericProfilesJList genericProfilesJPanel genericProfilesJScrollPane jLabel1 jLabel2 jLabel3 jPanel1 newProfileJButton newProfileJDialog newProfileNameJLabel newProfileNameJTextField okNewProfileJButton savedCaptureJRadioButton screenCaptureJRadioButton
var GenericModuleConfigurationJPanel__sinit int64 = 0
func GenericModuleConfigurationJPanel__clinit() int64 {
	if (GenericModuleConfigurationJPanel__sinit != 0) {
		return 0
	}
	GenericModuleConfigurationJPanel__sinit = 1
	JPanel__clinit()
	return 0
	return 0
}
func GenericModuleConfigurationJPanel__initFields(this int64) int64 {
	GenericModuleConfigurationJPanel__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	GenericModuleConfigurationJPanel__uset_stringUtil(this, StringUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	GenericModuleConfigurationJPanel__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func GenericModuleConfigurationJPanel__init_0(this int64) int64 {
	JPanel__init_0(this)
	if (jexc != 0) {
		return 0
	}
	GenericModuleConfigurationJPanel__initFields(this)
	jm_initComponents_0(this)
	if (jexc != 0) {
		return 0
	}
	jm_setGenericProfiles_1__hO(this, GenericProfiles__new_1(GenericProfiles__sget_DEFAULT_FILE()))
	if (jexc != 0) {
		return 0
	}
	jm_selectFirstElement_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func GenericModuleConfigurationJPanel__new_0() int64 {
	GenericModuleConfigurationJPanel__clinit()
	var this int64 = jnew(jcid_GenericModuleConfigurationJPanel, jsize_GenericModuleConfigurationJPanel)
	_ = this
	GenericModuleConfigurationJPanel__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func GenericModuleConfigurationJPanel__m_initComponents_0(this int64) int64 {
	GenericModuleConfigurationJPanel__uset_newProfileJDialog(this, JDialog__new_0())
	if (jexc != 0) {
		return 0
	}
	GenericModuleConfigurationJPanel__uset_okNewProfileJButton(this, JButton__new_0())
	if (jexc != 0) {
		return 0
	}
	GenericModuleConfigurationJPanel__uset_newProfileNameJLabel(this, JLabel__new_0())
	if (jexc != 0) {
		return 0
	}
	GenericModuleConfigurationJPanel__uset_newProfileNameJTextField(this, JTextField__new_0())
	if (jexc != 0) {
		return 0
	}
	GenericModuleConfigurationJPanel__uset_buttonGroup2(this, ButtonGroup__new_0())
	if (jexc != 0) {
		return 0
	}
	GenericModuleConfigurationJPanel__uset_genericJTabbedPane(this, JTabbedPane__new_0())
	if (jexc != 0) {
		return 0
	}
	GenericModuleConfigurationJPanel__uset_genericProfilesJPanel(this, JPanel__new_0())
	if (jexc != 0) {
		return 0
	}
	GenericModuleConfigurationJPanel__uset_genericProfilesJScrollPane(this, JScrollPane__new_0())
	if (jexc != 0) {
		return 0
	}
	GenericModuleConfigurationJPanel__uset_genericProfilesJList(this, JList__new_0())
	if (jexc != 0) {
		return 0
	}
	GenericModuleConfigurationJPanel__uset_newProfileJButton(this, JButton__new_0())
	if (jexc != 0) {
		return 0
	}
	GenericModuleConfigurationJPanel__uset_deleteProfileJButton(this, JButton__new_0())
	if (jexc != 0) {
		return 0
	}
	GenericModuleConfigurationJPanel__uset_jPanel1(this, JPanel__new_0())
	if (jexc != 0) {
		return 0
	}
	GenericModuleConfigurationJPanel__uset_screenCaptureJRadioButton(this, JRadioButton__new_0())
	if (jexc != 0) {
		return 0
	}
	GenericModuleConfigurationJPanel__uset_jLabel1(this, JLabel__new_0())
	if (jexc != 0) {
		return 0
	}
	GenericModuleConfigurationJPanel__uset_jLabel2(this, JLabel__new_0())
	if (jexc != 0) {
		return 0
	}
	GenericModuleConfigurationJPanel__uset_savedCaptureJRadioButton(this, JRadioButton__new_0())
	if (jexc != 0) {
		return 0
	}
	GenericModuleConfigurationJPanel__uset_captureMotionAnalysisJCheckBox(this, JCheckBox__new_0())
	if (jexc != 0) {
		return 0
	}
	GenericModuleConfigurationJPanel__uset_captureComparisonJCheckBox(this, JCheckBox__new_0())
	if (jexc != 0) {
		return 0
	}
	GenericModuleConfigurationJPanel__uset_jLabel3(this, JLabel__new_0())
	if (jexc != 0) {
		return 0
	}
	GenericModuleConfigurationJPanel__uset_blankGenericProfileActionsJPanel(this, JPanel__new_0())
	if (jexc != 0) {
		return 0
	}
	jm_setMinimumSize_1__hO(GenericModuleConfigurationJPanel__uget_newProfileJDialog(this), Dimension__new_2(250, 150))
	if (jexc != 0) {
		return 0
	}
	jm_setResizable_1__hZ(GenericModuleConfigurationJPanel__uget_newProfileJDialog(this), 0)
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(GenericModuleConfigurationJPanel__uget_okNewProfileJButton(this), jr_literal(&jls_0ee02db9c12b, "Ok"))
	if (jexc != 0) {
		return 0
	}
	jm_addActionListener_1__hO(GenericModuleConfigurationJPanel__uget_okNewProfileJButton(this), GenericModuleConfigurationJPanel_1__new_1(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(GenericModuleConfigurationJPanel__uget_newProfileNameJLabel(this), jr_literal(&jls_2dd67a122068, "New Profile Name"))
	if (jexc != 0) {
		return 0
	}
	var l_newProfileJDialogLayout int64 = GroupLayout__new_1(jm_getContentPane_0(GenericModuleConfigurationJPanel__uget_newProfileJDialog(this)))
	_ = l_newProfileJDialogLayout
	if (jexc != 0) {
		return 0
	}
	jm_setLayout_1__hO(jm_getContentPane_0(GenericModuleConfigurationJPanel__uget_newProfileJDialog(this)), l_newProfileJDialogLayout)
	if (jexc != 0) {
		return 0
	}
	jm_setHorizontalGroup_1__hU(l_newProfileJDialogLayout, jm_addGroup_1__hU(jm_createParallelGroup_1__hU(l_newProfileJDialogLayout, jgetf_LEADING(GroupLayout__sget_Alignment())), jm_addContainerGap_2__hII(jm_addGroup_1__hU(jm_createSequentialGroup_0(l_newProfileJDialogLayout), jm_addGroup_1__hU(jm_addGroup_1__hU(jm_addGroup_1__hU(jm_createParallelGroup_1__hU(l_newProfileJDialogLayout, jgetf_LEADING(GroupLayout__sget_Alignment())), jm_addComponent_1__hO(jm_addGap_3__hIII(jm_createSequentialGroup_0(l_newProfileJDialogLayout), 80, 80, 80), GenericModuleConfigurationJPanel__uget_newProfileNameJLabel(this))), jm_addComponent_4__hOUIU(jm_addGap_3__hIII(jm_createSequentialGroup_0(l_newProfileJDialogLayout), 30, 30, 30), GenericModuleConfigurationJPanel__uget_newProfileNameJTextField(this), GroupLayout__sget_PREFERRED_SIZE(), 180, GroupLayout__sget_PREFERRED_SIZE())), jm_addComponent_1__hO(jm_addGap_3__hIII(jm_createSequentialGroup_0(l_newProfileJDialogLayout), 100, 100, 100), GenericModuleConfigurationJPanel__uget_okNewProfileJButton(this)))), 35, Short__sget_MAX_VALUE())))
	if (jexc != 0) {
		return 0
	}
	jm_setVerticalGroup_1__hU(l_newProfileJDialogLayout, jm_addGroup_1__hU(jm_createParallelGroup_1__hU(l_newProfileJDialogLayout, jgetf_LEADING(GroupLayout__sget_Alignment())), jm_addComponent_1__hO(jm_addGap_3__hIII(jm_addComponent_4__hOUUU(jm_addGap_3__hIII(jm_addComponent_1__hO(jm_addGap_3__hIII(jm_createSequentialGroup_0(l_newProfileJDialogLayout), 10, 10, 10), GenericModuleConfigurationJPanel__uget_newProfileNameJLabel(this)), 16, 16, 16), GenericModuleConfigurationJPanel__uget_newProfileNameJTextField(this), GroupLayout__sget_PREFERRED_SIZE(), GroupLayout__sget_DEFAULT_SIZE(), GroupLayout__sget_PREFERRED_SIZE()), 20, 20, 20), GenericModuleConfigurationJPanel__uget_okNewProfileJButton(this))))
	if (jexc != 0) {
		return 0
	}
	GenericModuleConfigurationJPanel__u_setLayout_1__hO(this, GridLayout__new_2(1, 0))
	if (jexc != 0) {
		return 0
	}
	GenericModuleConfigurationJPanel__u_setMinimumSize_1__hO(this, Dimension__new_2(400, 300))
	if (jexc != 0) {
		return 0
	}
	GenericModuleConfigurationJPanel__u_setPreferredSize_1__hO(this, Dimension__new_2(700, 700))
	if (jexc != 0) {
		return 0
	}
	jm_setToolTipText_1__hS(GenericModuleConfigurationJPanel__uget_genericJTabbedPane(this), jgetf_EMPTY_STRING(GenericModuleConfigurationJPanel__uget_stringUtil(this)))
	if (jexc != 0) {
		return 0
	}
	jm_setMinimumSize_1__hO(GenericModuleConfigurationJPanel__uget_genericJTabbedPane(this), Dimension__new_2(800, 600))
	if (jexc != 0) {
		return 0
	}
	jm_setMinimumSize_1__hO(GenericModuleConfigurationJPanel__uget_genericProfilesJPanel(this), Dimension__new_2(400, 300))
	if (jexc != 0) {
		return 0
	}
	jm_setPreferredSize_1__hO(GenericModuleConfigurationJPanel__uget_genericProfilesJPanel(this), Dimension__new_2(0, 0))
	if (jexc != 0) {
		return 0
	}
	jm_addListSelectionListener_1__hO(GenericModuleConfigurationJPanel__uget_genericProfilesJList(this), GenericModuleConfigurationJPanel_2__new_1(this))
	if (jexc != 0) {
		return 0
	}
	jm_setViewportView_1__hO(GenericModuleConfigurationJPanel__uget_genericProfilesJScrollPane(this), GenericModuleConfigurationJPanel__uget_genericProfilesJList(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(GenericModuleConfigurationJPanel__uget_newProfileJButton(this), jr_literal(&jls_ea6694867861, "New"))
	if (jexc != 0) {
		return 0
	}
	jm_setToolTipText_1__hS(GenericModuleConfigurationJPanel__uget_newProfileJButton(this), jr_literal(&jls_9da40eea39f4, "Creates a new profile"))
	if (jexc != 0) {
		return 0
	}
	jm_addActionListener_1__hO(GenericModuleConfigurationJPanel__uget_newProfileJButton(this), GenericModuleConfigurationJPanel_3__new_1(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(GenericModuleConfigurationJPanel__uget_deleteProfileJButton(this), jr_literal(&jls_a62d464f7d78, "Delete"))
	if (jexc != 0) {
		return 0
	}
	jm_setToolTipText_1__hS(GenericModuleConfigurationJPanel__uget_deleteProfileJButton(this), jr_literal(&jls_9ab55eadb266, "Deletes the selected profile"))
	if (jexc != 0) {
		return 0
	}
	jm_addActionListener_1__hO(GenericModuleConfigurationJPanel__uget_deleteProfileJButton(this), GenericModuleConfigurationJPanel_4__new_1(this))
	if (jexc != 0) {
		return 0
	}
	jm_setPreferredSize_1__hO(GenericModuleConfigurationJPanel__uget_jPanel1(this), Dimension__new_2(1000, 100))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(GenericModuleConfigurationJPanel__uget_screenCaptureJRadioButton(this), jr_literal(&jls_ab0ac645e577, "Screen Captures"))
	if (jexc != 0) {
		return 0
	}
	jm_setToolTipText_1__hS(GenericModuleConfigurationJPanel__uget_screenCaptureJRadioButton(this), jr_literal(&jls_d8c342686ae2, "Records the screen into memory for logical processing"))
	if (jexc != 0) {
		return 0
	}
	jm_setBorder_1__hU(GenericModuleConfigurationJPanel__uget_screenCaptureJRadioButton(this), BorderFactory__s_createEmptyBorder_4__hIIII(0, 0, 0, 0))
	if (jexc != 0) {
		return 0
	}
	jm_setMargin_1__hO(GenericModuleConfigurationJPanel__uget_screenCaptureJRadioButton(this), Insets__new_4(0, 0, 0, 0))
	if (jexc != 0) {
		return 0
	}
	jm_addActionListener_1__hO(GenericModuleConfigurationJPanel__uget_screenCaptureJRadioButton(this), GenericModuleConfigurationJPanel_5__new_1(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(GenericModuleConfigurationJPanel__uget_jLabel1(this), jr_literal(&jls_d04a4ebd8b2f, "Profile Options"))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(GenericModuleConfigurationJPanel__uget_jLabel2(this), jr_literal(&jls_5ec8e39e410c, "Process From:"))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(GenericModuleConfigurationJPanel__uget_savedCaptureJRadioButton(this), jr_literal(&jls_7e3b6b41c5b3, "Saved Images"))
	if (jexc != 0) {
		return 0
	}
	jm_setToolTipText_1__hS(GenericModuleConfigurationJPanel__uget_savedCaptureJRadioButton(this), jr_literal(&jls_fc577ce5f3be, "Loads images from files for logical processing.  Usually for debugging your profile actions"))
	if (jexc != 0) {
		return 0
	}
	jm_setBorder_1__hU(GenericModuleConfigurationJPanel__uget_savedCaptureJRadioButton(this), BorderFactory__s_createEmptyBorder_4__hIIII(0, 0, 0, 0))
	if (jexc != 0) {
		return 0
	}
	jm_setMargin_1__hO(GenericModuleConfigurationJPanel__uget_savedCaptureJRadioButton(this), Insets__new_4(0, 0, 0, 0))
	if (jexc != 0) {
		return 0
	}
	jm_addActionListener_1__hO(GenericModuleConfigurationJPanel__uget_savedCaptureJRadioButton(this), GenericModuleConfigurationJPanel_6__new_1(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(GenericModuleConfigurationJPanel__uget_captureMotionAnalysisJCheckBox(this), jr_literal(&jls_febbfa9c7431, "Motion Analysis"))
	if (jexc != 0) {
		return 0
	}
	jm_setToolTipText_1__hS(GenericModuleConfigurationJPanel__uget_captureMotionAnalysisJCheckBox(this), jr_literal(&jls_684484e7d479, "Uses image comparison and contraints to locate moving objects"))
	if (jexc != 0) {
		return 0
	}
	jm_setBorder_1__hU(GenericModuleConfigurationJPanel__uget_captureMotionAnalysisJCheckBox(this), BorderFactory__s_createEmptyBorder_4__hIIII(0, 0, 0, 0))
	if (jexc != 0) {
		return 0
	}
	jm_setMargin_1__hO(GenericModuleConfigurationJPanel__uget_captureMotionAnalysisJCheckBox(this), Insets__new_4(0, 0, 0, 0))
	if (jexc != 0) {
		return 0
	}
	jm_addActionListener_1__hO(GenericModuleConfigurationJPanel__uget_captureMotionAnalysisJCheckBox(this), GenericModuleConfigurationJPanel_7__new_1(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(GenericModuleConfigurationJPanel__uget_captureComparisonJCheckBox(this), jr_literal(&jls_dd00b3109fa4, "Comparison"))
	if (jexc != 0) {
		return 0
	}
	jm_setToolTipText_1__hS(GenericModuleConfigurationJPanel__uget_captureComparisonJCheckBox(this), jr_literal(&jls_e6ed40714b8a, "Compares the last two input images for multi image logic"))
	if (jexc != 0) {
		return 0
	}
	jm_setBorder_1__hU(GenericModuleConfigurationJPanel__uget_captureComparisonJCheckBox(this), BorderFactory__s_createEmptyBorder_4__hIIII(0, 0, 0, 0))
	if (jexc != 0) {
		return 0
	}
	jm_setMargin_1__hO(GenericModuleConfigurationJPanel__uget_captureComparisonJCheckBox(this), Insets__new_4(0, 0, 0, 0))
	if (jexc != 0) {
		return 0
	}
	jm_addActionListener_1__hO(GenericModuleConfigurationJPanel__uget_captureComparisonJCheckBox(this), GenericModuleConfigurationJPanel_8__new_1(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(GenericModuleConfigurationJPanel__uget_jLabel3(this), jr_literal(&jls_86e80b6e11bb, "Image Processing:"))
	if (jexc != 0) {
		return 0
	}
	jm_setToolTipText_1__hS(GenericModuleConfigurationJPanel__uget_jLabel3(this), jr_literal(&jls_ccfedd5d6305, "Turns on/off various extended image processing"))
	if (jexc != 0) {
		return 0
	}
	var l_jPanel1Layout int64 = GroupLayout__new_1(GenericModuleConfigurationJPanel__uget_jPanel1(this))
	_ = l_jPanel1Layout
	if (jexc != 0) {
		return 0
	}
	jm_setLayout_1__hO(GenericModuleConfigurationJPanel__uget_jPanel1(this), l_jPanel1Layout)
	if (jexc != 0) {
		return 0
	}
	jm_setHorizontalGroup_1__hU(l_jPanel1Layout, jm_addGroup_1__hU(jm_createParallelGroup_1__hU(l_jPanel1Layout, jgetf_LEADING(GroupLayout__sget_Alignment())), jm_addContainerGap_2__hII(jm_addGroup_1__hU(jm_createSequentialGroup_0(l_jPanel1Layout), jm_addComponent_1__hO(jm_addComponent_1__hO(jm_addComponent_1__hO(jm_addComponent_1__hO(jm_addComponent_1__hO(jm_addComponent_1__hO(jm_addComponent_1__hO(jm_createParallelGroup_1__hU(l_jPanel1Layout, jgetf_LEADING(GroupLayout__sget_Alignment())), GenericModuleConfigurationJPanel__uget_screenCaptureJRadioButton(this)), GenericModuleConfigurationJPanel__uget_jLabel1(this)), GenericModuleConfigurationJPanel__uget_jLabel2(this)), GenericModuleConfigurationJPanel__uget_savedCaptureJRadioButton(this)), GenericModuleConfigurationJPanel__uget_captureMotionAnalysisJCheckBox(this)), GenericModuleConfigurationJPanel__uget_captureComparisonJCheckBox(this)), GenericModuleConfigurationJPanel__uget_jLabel3(this))), 22, Short__sget_MAX_VALUE())))
	if (jexc != 0) {
		return 0
	}
	jm_setVerticalGroup_1__hU(l_jPanel1Layout, jm_addGroup_1__hU(jm_createParallelGroup_1__hU(l_jPanel1Layout, jgetf_LEADING(GroupLayout__sget_Alignment())), jm_addContainerGap_2__hII(jm_addComponent_1__hO(jm_addPreferredGap_1__hU(jm_addComponent_1__hO(jm_addGap_3__hIII(jm_addComponent_1__hO(jm_addPreferredGap_1__hU(jm_addComponent_1__hO(jm_addPreferredGap_1__hU(jm_addComponent_1__hO(jm_addGap_3__hIII(jm_addComponent_1__hO(jm_addPreferredGap_1__hU(jm_addComponent_1__hO(jm_createSequentialGroup_0(l_jPanel1Layout), GenericModuleConfigurationJPanel__uget_jLabel1(this)), jgetf_RELATED(LayoutStyle__sget_ComponentPlacement())), GenericModuleConfigurationJPanel__uget_jLabel2(this)), 7, 7, 7), GenericModuleConfigurationJPanel__uget_screenCaptureJRadioButton(this)), jgetf_RELATED(LayoutStyle__sget_ComponentPlacement())), GenericModuleConfigurationJPanel__uget_savedCaptureJRadioButton(this)), jgetf_RELATED(LayoutStyle__sget_ComponentPlacement())), GenericModuleConfigurationJPanel__uget_jLabel3(this)), 7, 7, 7), GenericModuleConfigurationJPanel__uget_captureComparisonJCheckBox(this)), jgetf_RELATED(LayoutStyle__sget_ComponentPlacement())), GenericModuleConfigurationJPanel__uget_captureMotionAnalysisJCheckBox(this)), 106, Short__sget_MAX_VALUE())))
	if (jexc != 0) {
		return 0
	}
	var l_genericProfilesJPanelLayout int64 = GroupLayout__new_1(GenericModuleConfigurationJPanel__uget_genericProfilesJPanel(this))
	_ = l_genericProfilesJPanelLayout
	if (jexc != 0) {
		return 0
	}
	jm_setLayout_1__hO(GenericModuleConfigurationJPanel__uget_genericProfilesJPanel(this), l_genericProfilesJPanelLayout)
	if (jexc != 0) {
		return 0
	}
	jm_setHorizontalGroup_1__hU(l_genericProfilesJPanelLayout, jm_addGroup_1__hU(jm_createParallelGroup_1__hU(l_genericProfilesJPanelLayout, jgetf_LEADING(GroupLayout__sget_Alignment())), jm_addContainerGap_0(jm_addGroup_1__hU(jm_createSequentialGroup_0(l_genericProfilesJPanelLayout), jm_addGroup_1__hU(jm_addGroup_1__hU(jm_createParallelGroup_1__hU(l_genericProfilesJPanelLayout, jgetf_LEADING(GroupLayout__sget_Alignment())), jm_addComponent_1__hO(jm_addPreferredGap_1__hU(jm_addComponent_1__hO(jm_createSequentialGroup_0(l_genericProfilesJPanelLayout), GenericModuleConfigurationJPanel__uget_newProfileJButton(this)), jgetf_RELATED(LayoutStyle__sget_ComponentPlacement())), GenericModuleConfigurationJPanel__uget_deleteProfileJButton(this))), jm_addComponent_4__hOUII(jm_addPreferredGap_1__hU(jm_addComponent_4__hOUUU(jm_createSequentialGroup_0(l_genericProfilesJPanelLayout), GenericModuleConfigurationJPanel__uget_genericProfilesJScrollPane(this), GroupLayout__sget_PREFERRED_SIZE(), GroupLayout__sget_DEFAULT_SIZE(), GroupLayout__sget_PREFERRED_SIZE()), jgetf_RELATED(LayoutStyle__sget_ComponentPlacement())), GenericModuleConfigurationJPanel__uget_jPanel1(this), GroupLayout__sget_DEFAULT_SIZE(), 119, Short__sget_MAX_VALUE()))))))
	if (jexc != 0) {
		return 0
	}
	jm_setVerticalGroup_1__hU(l_genericProfilesJPanelLayout, jm_addGroup_1__hU(jm_createParallelGroup_1__hU(l_genericProfilesJPanelLayout, jgetf_LEADING(GroupLayout__sget_Alignment())), jm_addGroup_1__hU(jm_addPreferredGap_1__hU(jm_addGroup_1__hU(jm_createSequentialGroup_0(l_genericProfilesJPanelLayout), jm_addComponent_1__hO(jm_addComponent_1__hO(jm_createParallelGroup_1__hU(l_genericProfilesJPanelLayout, jgetf_BASELINE(GroupLayout__sget_Alignment())), GenericModuleConfigurationJPanel__uget_newProfileJButton(this)), GenericModuleConfigurationJPanel__uget_deleteProfileJButton(this))), jgetf_RELATED(LayoutStyle__sget_ComponentPlacement())), jm_addComponent_4__hOUII(jm_addComponent_4__hOUII(jm_createParallelGroup_1__hU(l_genericProfilesJPanelLayout, jgetf_LEADING(GroupLayout__sget_Alignment())), GenericModuleConfigurationJPanel__uget_jPanel1(this), GroupLayout__sget_DEFAULT_SIZE(), 246, Short__sget_MAX_VALUE()), GenericModuleConfigurationJPanel__uget_genericProfilesJScrollPane(this), GroupLayout__sget_DEFAULT_SIZE(), 246, Short__sget_MAX_VALUE()))))
	if (jexc != 0) {
		return 0
	}
	jm_addTab_2__hSO(GenericModuleConfigurationJPanel__uget_genericJTabbedPane(this), jr_literal(&jls_1741bf950e3f, "Profiles"), GenericModuleConfigurationJPanel__uget_genericProfilesJPanel(this))
	if (jexc != 0) {
		return 0
	}
	var l_blankGenericProfileActionsJPanelLayout int64 = GroupLayout__new_1(GenericModuleConfigurationJPanel__uget_blankGenericProfileActionsJPanel(this))
	_ = l_blankGenericProfileActionsJPanelLayout
	if (jexc != 0) {
		return 0
	}
	jm_setLayout_1__hO(GenericModuleConfigurationJPanel__uget_blankGenericProfileActionsJPanel(this), l_blankGenericProfileActionsJPanelLayout)
	if (jexc != 0) {
		return 0
	}
	jm_setHorizontalGroup_1__hU(l_blankGenericProfileActionsJPanelLayout, jm_addGap_3__hIII(jm_createParallelGroup_1__hU(l_blankGenericProfileActionsJPanelLayout, jgetf_LEADING(GroupLayout__sget_Alignment())), 0, 395, Short__sget_MAX_VALUE()))
	if (jexc != 0) {
		return 0
	}
	jm_setVerticalGroup_1__hU(l_blankGenericProfileActionsJPanelLayout, jm_addGap_3__hIII(jm_createParallelGroup_1__hU(l_blankGenericProfileActionsJPanelLayout, jgetf_LEADING(GroupLayout__sget_Alignment())), 0, 275, Short__sget_MAX_VALUE()))
	if (jexc != 0) {
		return 0
	}
	jm_addTab_2__hSO(GenericModuleConfigurationJPanel__uget_genericJTabbedPane(this), jr_literal(&jls_ccc893834000, "Actions"), GenericModuleConfigurationJPanel__uget_blankGenericProfileActionsJPanel(this))
	if (jexc != 0) {
		return 0
	}
	GenericModuleConfigurationJPanel__u_add_1__hO(this, GenericModuleConfigurationJPanel__uget_genericJTabbedPane(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func GenericModuleConfigurationJPanel__m_savedCaptureJRadioButtonActionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	for {
		if jt(jm_isSelected_0(GenericModuleConfigurationJPanel__uget_savedCaptureJRadioButton(this))) {
			jm_putF_3__hSOS(GenericModuleConfigurationJPanel__uget_logUtil(this), jr_literal(&jls_6023c3d6b712, "Selected"), this, jr_literal(&jls_85bc4e95970d, "savedCaptureJRadioButtonActionPerformed"))
			if (jexc != 0) {
				break
			}
			jm_add_1__hU(jm_getSelectedGenericProfile_0(this), GenericProfileDataWorkerType__sget_SAVED_CAPTURE())
			if (jexc != 0) {
				break
			}
			jm_remove_1__hU(jm_getSelectedGenericProfile_0(this), GenericProfileDataWorkerType__sget_SCREEN_CAPTURE())
			if (jexc != 0) {
				break
			}
			jm_setSelected_1__hZ(GenericModuleConfigurationJPanel__uget_screenCaptureJRadioButton(this), 0)
			if (jexc != 0) {
				break
			}
			jm_save_0(jm_getGenericProfiles_0(this))
			if (jexc != 0) {
				break
			}
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(GenericModuleConfigurationJPanel__uget_logUtil(this), jgetf_EXCEPTION(GenericModuleConfigurationJPanel__uget_commonStrings(this)), this, jr_literal(&jls_85bc4e95970d, "savedCaptureJRadioButtonActionPerformed"), l_e)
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
func GenericModuleConfigurationJPanel__m_screenCaptureJRadioButtonActionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	for {
		if jt(jm_isSelected_0(GenericModuleConfigurationJPanel__uget_screenCaptureJRadioButton(this))) {
			jm_putF_3__hSOS(GenericModuleConfigurationJPanel__uget_logUtil(this), jr_literal(&jls_6023c3d6b712, "Selected"), this, jr_literal(&jls_c2fa6318ab5f, "screenCaptureJRadioButtonActionPerformed"))
			if (jexc != 0) {
				break
			}
			jm_add_1__hU(jm_getSelectedGenericProfile_0(this), GenericProfileDataWorkerType__sget_SCREEN_CAPTURE())
			if (jexc != 0) {
				break
			}
			jm_remove_1__hU(jm_getSelectedGenericProfile_0(this), GenericProfileDataWorkerType__sget_SAVED_CAPTURE())
			if (jexc != 0) {
				break
			}
			jm_setSelected_1__hZ(GenericModuleConfigurationJPanel__uget_savedCaptureJRadioButton(this), 0)
			if (jexc != 0) {
				break
			}
			jm_save_0(jm_getGenericProfiles_0(this))
			if (jexc != 0) {
				break
			}
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(GenericModuleConfigurationJPanel__uget_logUtil(this), jgetf_EXCEPTION(GenericModuleConfigurationJPanel__uget_commonStrings(this)), this, jr_literal(&jls_c2fa6318ab5f, "screenCaptureJRadioButtonActionPerformed"), l_e)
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
func GenericModuleConfigurationJPanel__m_captureMotionAnalysisJCheckBoxActionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	for {
		if jt(jm_isSelected_0(GenericModuleConfigurationJPanel__uget_captureMotionAnalysisJCheckBox(this))) {
			jm_add_1__hU(jm_getSelectedGenericProfile_0(this), GenericProfileDataWorkerType__sget_MOTION())
			if (jexc != 0) {
				break
			}
		} else {
			jm_remove_1__hU(jm_getSelectedGenericProfile_0(this), GenericProfileDataWorkerType__sget_MOTION())
			if (jexc != 0) {
				break
			}
		}
		jm_save_0(jm_getGenericProfiles_0(this))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(GenericModuleConfigurationJPanel__uget_logUtil(this), jgetf_EXCEPTION(GenericModuleConfigurationJPanel__uget_commonStrings(this)), this, jr_literal(&jls_03bff539f9c1, "captureComparisonJCheckBoxActionPerformed"), l_e)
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
func GenericModuleConfigurationJPanel__m_captureComparisonJCheckBoxActionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	for {
		if jt(jm_isSelected_0(GenericModuleConfigurationJPanel__uget_captureComparisonJCheckBox(this))) {
			jm_add_1__hU(jm_getSelectedGenericProfile_0(this), GenericProfileDataWorkerType__sget_COMPARISON())
			if (jexc != 0) {
				break
			}
		} else {
			jm_remove_1__hU(jm_getSelectedGenericProfile_0(this), GenericProfileDataWorkerType__sget_COMPARISON())
			if (jexc != 0) {
				break
			}
		}
		jm_save_0(jm_getGenericProfiles_0(this))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(GenericModuleConfigurationJPanel__uget_logUtil(this), jgetf_EXCEPTION(GenericModuleConfigurationJPanel__uget_commonStrings(this)), this, jr_literal(&jls_03bff539f9c1, "captureComparisonJCheckBoxActionPerformed"), l_e)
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
func GenericModuleConfigurationJPanel__m_updateProfileUI_1__pS(this int64, p_profileNameString int64) int64 {
	var l_profileNameString int64 = p_profileNameString
	_ = l_profileNameString
	jm_removeAll_0(jm_getBlankGenericProfileActionsJPanel_0(this))
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_profileNameString != 0))) {
		var l_genericProfileActionsJPanel int64 = GenericProfileActionsJPanel__new_0()
		_ = l_genericProfileActionsJPanel
		if (jexc != 0) {
			return 0
		}
		jm_setSelectedGenericProfile_1__hU(this, jm_get_1__hS(jm_getGenericProfiles_0(this), l_profileNameString))
		if (jexc != 0) {
			return 0
		}
		jm_setGenericProfileActions_1__hO(jm_getSelectedGenericProfile_0(this), GenericProfileActions__new_2(l_genericProfileActionsJPanel, l_profileNameString))
		if (jexc != 0) {
			return 0
		}
		jm_setGenericProfileActions_1__hU(l_genericProfileActionsJPanel, jm_getGenericProfileActions_0(jm_getSelectedGenericProfile_0(this)))
		if (jexc != 0) {
			return 0
		}
		jm_selectFirstElement_0(l_genericProfileActionsJPanel)
		if (jexc != 0) {
			return 0
		}
		var l_layout int64 = jm_getLayout_0(jm_getBlankGenericProfileActionsJPanel_0(this))
		_ = l_layout
		if (jexc != 0) {
			return 0
		}
		jm_setHorizontalGroup_1__hU(l_layout, jm_addComponent_4__hOUUU(jm_addGap_3__hIII(jm_createParallelGroup_1__hU(l_layout, jgetf_LEADING(GroupLayout__sget_Alignment())), 0, 395, Short__sget_MAX_VALUE()), l_genericProfileActionsJPanel, GroupLayout__sget_PREFERRED_SIZE(), GroupLayout__sget_DEFAULT_SIZE(), GroupLayout__sget_PREFERRED_SIZE()))
		if (jexc != 0) {
			return 0
		}
		jm_setVerticalGroup_1__hU(l_layout, jm_addComponent_4__hOUUU(jm_addGap_3__hIII(jm_createParallelGroup_1__hU(l_layout, jgetf_LEADING(GroupLayout__sget_Alignment())), 0, 256, Short__sget_MAX_VALUE()), l_genericProfileActionsJPanel, GroupLayout__sget_PREFERRED_SIZE(), GroupLayout__sget_DEFAULT_SIZE(), GroupLayout__sget_PREFERRED_SIZE()))
		if (jexc != 0) {
			return 0
		}
		jm_updateProfileOptions_0(this)
		if (jexc != 0) {
			return 0
		}
		jm_putF_3__hSOS(GenericModuleConfigurationJPanel__uget_logUtil(this), jr_literal(&jls_49202ad5d432, "Setting Configuration Profile JPanel"), this, jr_literal(&jls_8684cd99e4f4, "updateProfileUI"))
		if (jexc != 0) {
			return 0
		}
	} else {
		jm_putF_3__hSOS(GenericModuleConfigurationJPanel__uget_logUtil(this), jr_literal(&jls_99efebb3db12, "Null Configuration Profile"), this, jr_literal(&jls_8684cd99e4f4, "updateProfileUI"))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func GenericModuleConfigurationJPanel__m_selectFirstElement_0(this int64) int64 {
	jm_setModel_1__hU(GenericModuleConfigurationJPanel__uget_genericProfilesJList(this), jm_getListModel_0(jm_getDefaultListModelHelper_0(jm_getGenericProfiles_0(this))))
	if (jexc != 0) {
		return 0
	}
	if jt(jb((jm_getSize_0(jm_getModel_0(GenericModuleConfigurationJPanel__uget_genericProfilesJList(this))) > 0))) {
		jm_setSelectedValue_2__hUZ(GenericModuleConfigurationJPanel__uget_genericProfilesJList(this), jm_getElementAt_1__hI(jm_getModel_0(GenericModuleConfigurationJPanel__uget_genericProfilesJList(this)), 0), 1)
		if (jexc != 0) {
			return 0
		}
		jm_updateProfileUI_1__hO(this, jm_getElementAt_1__hI(jm_getModel_0(GenericModuleConfigurationJPanel__uget_genericProfilesJList(this)), 0))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func GenericModuleConfigurationJPanel__m_updateProfileOptions_0(this int64) int64 {
	jm_putF_3__hSOS(GenericModuleConfigurationJPanel__uget_logUtil(this), jgetf_START(GenericModuleConfigurationJPanel__uget_commonStrings(this)), this, jr_literal(&jls_fad02841d8a4, "updateProfileOptions"))
	if (jexc != 0) {
		return 0
	}
	var l_genericProfile int64 = jm_getSelectedGenericProfile_0(this)
	_ = l_genericProfile
	if (jexc != 0) {
		return 0
	}
	var l_vector int64 = jm_getGenericProfileDataWorkerTypeVector_0(l_genericProfile)
	_ = l_vector
	if (jexc != 0) {
		return 0
	}
	jm_setSelected_1__hZ(GenericModuleConfigurationJPanel__uget_screenCaptureJRadioButton(this), 0)
	if (jexc != 0) {
		return 0
	}
	jm_setSelected_1__hZ(GenericModuleConfigurationJPanel__uget_savedCaptureJRadioButton(this), 0)
	if (jexc != 0) {
		return 0
	}
	jm_setSelected_1__hZ(GenericModuleConfigurationJPanel__uget_captureComparisonJCheckBox(this), 0)
	if (jexc != 0) {
		return 0
	}
	jm_setSelected_1__hZ(GenericModuleConfigurationJPanel__uget_captureMotionAnalysisJCheckBox(this), 0)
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
		var jfirst_N80495 bool = true
		_ = jfirst_N80495
		for {
			if (!jfirst_N80495) {
				l_index = ji((l_index + 1))
			}
			jfirst_N80495 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_genericProfileDataWorkerType int64 = jm_get_1__hI(l_vector, l_index)
			_ = l_genericProfileDataWorkerType
			if (jexc != 0) {
				break
			}
			jm_putF_3__hSOS(GenericModuleConfigurationJPanel__uget_logUtil(this), jr_concat(jr_concat(jm_getName_0(l_genericProfile), jr_literal(&jls_215a7b33e981, " has GenericProfileDataWorkerType: ")), jm_toString_0(l_genericProfileDataWorkerType)), this, jr_literal(&jls_fad02841d8a4, "updateProfileOptions"))
			if (jexc != 0) {
				break
			}
			if jt(jb((l_genericProfileDataWorkerType == GenericProfileDataWorkerType__sget_SCREEN_CAPTURE()))) {
				jm_putF_3__hSOS(GenericModuleConfigurationJPanel__uget_logUtil(this), jr_literal(&jls_339c4df098fb, "Screen Capture Selected"), this, jr_literal(&jls_fad02841d8a4, "updateProfileOptions"))
				if (jexc != 0) {
					break
				}
				jm_setSelected_1__hZ(GenericModuleConfigurationJPanel__uget_screenCaptureJRadioButton(this), 1)
				if (jexc != 0) {
					break
				}
			} else if jt(jb((l_genericProfileDataWorkerType == GenericProfileDataWorkerType__sget_SAVED_CAPTURE()))) {
				jm_putF_3__hSOS(GenericModuleConfigurationJPanel__uget_logUtil(this), jr_literal(&jls_c199774956bf, "Saved Capture Selected"), this, jr_literal(&jls_fad02841d8a4, "updateProfileOptions"))
				if (jexc != 0) {
					break
				}
				jm_setSelected_1__hZ(GenericModuleConfigurationJPanel__uget_savedCaptureJRadioButton(this), 1)
				if (jexc != 0) {
					break
				}
			} else if jt(jb((l_genericProfileDataWorkerType == GenericProfileDataWorkerType__sget_COMPARISON()))) {
				jm_putF_3__hSOS(GenericModuleConfigurationJPanel__uget_logUtil(this), jr_literal(&jls_ee2e67cb4df0, "Checking Comparison Box"), this, jr_literal(&jls_fad02841d8a4, "updateProfileOptions"))
				if (jexc != 0) {
					break
				}
				jm_setSelected_1__hZ(GenericModuleConfigurationJPanel__uget_captureComparisonJCheckBox(this), 1)
				if (jexc != 0) {
					break
				}
			} else if jt(jb((l_genericProfileDataWorkerType == GenericProfileDataWorkerType__sget_MOTION()))) {
				jm_putF_3__hSOS(GenericModuleConfigurationJPanel__uget_logUtil(this), jr_literal(&jls_3efc1d6a843e, "Checking Motion Box"), this, jr_literal(&jls_fad02841d8a4, "updateProfileOptions"))
				if (jexc != 0) {
					break
				}
				jm_setSelected_1__hZ(GenericModuleConfigurationJPanel__uget_captureMotionAnalysisJCheckBox(this), 1)
				if (jexc != 0) {
					break
				}
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	if jt(jb((jt(jnot(jm_isSelected_0(GenericModuleConfigurationJPanel__uget_screenCaptureJRadioButton(this)))) && jt(jnot(jm_isSelected_0(GenericModuleConfigurationJPanel__uget_savedCaptureJRadioButton(this))))))) {
		jm_setSelected_1__hZ(GenericModuleConfigurationJPanel__uget_screenCaptureJRadioButton(this), 1)
		if (jexc != 0) {
			return 0
		}
		jm_add_1__hU(jm_getSelectedGenericProfile_0(this), GenericProfileDataWorkerType__sget_SCREEN_CAPTURE())
		if (jexc != 0) {
			return 0
		}
	}
	jm_putF_3__hUOS(GenericModuleConfigurationJPanel__uget_logUtil(this), jgetf_END(GenericModuleConfigurationJPanel__uget_commonStrings(this)), this, jr_literal(&jls_fad02841d8a4, "updateProfileOptions"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func GenericModuleConfigurationJPanel__m_getBlankGenericProfileActionsJPanel_0(this int64) int64 {
	return GenericModuleConfigurationJPanel__uget_blankGenericProfileActionsJPanel(this)
	return 0
	return 0
}
func GenericModuleConfigurationJPanel__m_setBlankGenericProfileActionsJPanel_1__pO(this int64, p_blankGenericProfileActionsJPanel int64) int64 {
	var l_blankGenericProfileActionsJPanel int64 = p_blankGenericProfileActionsJPanel
	_ = l_blankGenericProfileActionsJPanel
	GenericModuleConfigurationJPanel__uset_blankGenericProfileActionsJPanel(this, l_blankGenericProfileActionsJPanel)
	return 0
	return 0
}
func GenericModuleConfigurationJPanel__m_getGenericProfiles_0(this int64) int64 {
	return GenericModuleConfigurationJPanel__uget_genericProfiles(this)
	return 0
	return 0
}
func GenericModuleConfigurationJPanel__m_setGenericProfiles_1__pO(this int64, p_genericProfiles int64) int64 {
	var l_genericProfiles int64 = p_genericProfiles
	_ = l_genericProfiles
	GenericModuleConfigurationJPanel__uset_genericProfiles(this, l_genericProfiles)
	return 0
	return 0
}
func GenericModuleConfigurationJPanel__m_getSelectedGenericProfile_0(this int64) int64 {
	return GenericModuleConfigurationJPanel__uget_selectedGenericProfile(this)
	return 0
	return 0
}
func GenericModuleConfigurationJPanel__m_setSelectedGenericProfile_1__pO(this int64, p_selectedGenericProfile int64) int64 {
	var l_selectedGenericProfile int64 = p_selectedGenericProfile
	_ = l_selectedGenericProfile
	GenericModuleConfigurationJPanel__uset_selectedGenericProfile(this, l_selectedGenericProfile)
	return 0
	return 0
}
func GenericModuleConfigurationJPanel__m_genericProfilesJListValueChanged_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	for {
		var l_profileNameString int64 = jm_getSelectedValue_0(GenericModuleConfigurationJPanel__uget_genericProfilesJList(this))
		_ = l_profileNameString
		if (jexc != 0) {
			break
		}
		jm_updateProfileUI_1__hS(this, l_profileNameString)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(GenericModuleConfigurationJPanel__uget_logUtil(this), jgetf_EXCEPTION(GenericModuleConfigurationJPanel__uget_commonStrings(this)), this, jr_literal(&jls_ac7a473cd942, "genericProfilesJListValueChanged"), l_e)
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
func GenericModuleConfigurationJPanel__m_deleteProfileJButtonActionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	for {
		var l_anyType int64 = jm_getSelectedValues_0(GenericModuleConfigurationJPanel__uget_genericProfilesJList(this))
		_ = l_anyType
		if (jexc != 0) {
			break
		}
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N82028 bool = true
			_ = jfirst_N82028
			for {
				if (!jfirst_N82028) {
					l_index = ji((l_index + 1))
				}
				jfirst_N82028 = false
				if (!jt(jb((l_index < jr_alen(l_anyType))))) {
					break
				}
				var l_nextSelectedValueString int64 = jr_aget(l_anyType, l_index)
				_ = l_nextSelectedValueString
				if (jexc != 0) {
					break
				}
				jm_remove_1__hS(jm_getGenericProfiles_0(this), l_nextSelectedValueString)
				if (jexc != 0) {
					break
				}
			}
		}
		if (jexc != 0) {
			break
		}
		jm_selectFirstElement_0(this)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(GenericModuleConfigurationJPanel__uget_logUtil(this), jgetf_EXCEPTION(GenericModuleConfigurationJPanel__uget_commonStrings(this)), this, jr_literal(&jls_619069b0e40f, "deleteProfileJButtonActionPerformed"), l_e)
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
func GenericModuleConfigurationJPanel__m_okNewProfileJButtonActionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	for {
		var l_newProfileName int64 = jm_getText_0(GenericModuleConfigurationJPanel__uget_newProfileNameJTextField(this))
		_ = l_newProfileName
		if (jexc != 0) {
			break
		}
		jm_add_1__hS(jm_getGenericProfiles_0(this), l_newProfileName)
		if (jexc != 0) {
			break
		}
		jm_setModel_1__hU(GenericModuleConfigurationJPanel__uget_genericProfilesJList(this), jm_getListModel_0(jm_getDefaultListModelHelper_0(jm_getGenericProfiles_0(this))))
		if (jexc != 0) {
			break
		}
		jm_setSelectedValue_2__hSZ(GenericModuleConfigurationJPanel__uget_genericProfilesJList(this), l_newProfileName, 1)
		if (jexc != 0) {
			break
		}
		jm_setVisible_1__hZ(GenericModuleConfigurationJPanel__uget_newProfileJDialog(this), 0)
		if (jexc != 0) {
			break
		}
		jm_updateProfileUI_1__hS(this, l_newProfileName)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(GenericModuleConfigurationJPanel__uget_logUtil(this), jgetf_EXCEPTION(GenericModuleConfigurationJPanel__uget_commonStrings(this)), this, jr_literal(&jls_efb52f594e8e, "okNewProfileJButtonActionPerformed"), l_e)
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
func GenericModuleConfigurationJPanel__m_newProfileJButtonActionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	jm_setVisible_1__hZ(GenericModuleConfigurationJPanel__uget_newProfileJDialog(this), 1)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
// jclass GenericModuleConfigurationJPanel_1 extends ActionListener
// jfield GenericModuleConfigurationJPanel_1 jouter
// jouter GenericModuleConfigurationJPanel_1 GenericModuleConfigurationJPanel
func GenericModuleConfigurationJPanel_1__clinit() int64 {
	return 0
	return 0
}
func GenericModuleConfigurationJPanel_1__initFields(this int64) int64 {
	return 0
	return 0
}
func GenericModuleConfigurationJPanel_1__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_GenericModuleConfigurationJPanel_1, jsize_GenericModuleConfigurationJPanel_1)
	_ = this
	GenericModuleConfigurationJPanel_1__uset_jouter(this, p_jouter)
	ActionListener__init_0(this)
	if (jexc != 0) {
		return 0
	}
	GenericModuleConfigurationJPanel_1__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func GenericModuleConfigurationJPanel_1__m_actionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	GenericModuleConfigurationJPanel_1__u_okNewProfileJButtonActionPerformed_1__hU(this, l_evt)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
// jclass GenericModuleConfigurationJPanel_2 extends ListSelectionListener
// jfield GenericModuleConfigurationJPanel_2 jouter
// jouter GenericModuleConfigurationJPanel_2 GenericModuleConfigurationJPanel
func GenericModuleConfigurationJPanel_2__clinit() int64 {
	return 0
	return 0
}
func GenericModuleConfigurationJPanel_2__initFields(this int64) int64 {
	return 0
	return 0
}
func GenericModuleConfigurationJPanel_2__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_GenericModuleConfigurationJPanel_2, jsize_GenericModuleConfigurationJPanel_2)
	_ = this
	GenericModuleConfigurationJPanel_2__uset_jouter(this, p_jouter)
	ListSelectionListener__init_0(this)
	if (jexc != 0) {
		return 0
	}
	GenericModuleConfigurationJPanel_2__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func GenericModuleConfigurationJPanel_2__m_valueChanged_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	GenericModuleConfigurationJPanel_2__u_genericProfilesJListValueChanged_1__hU(this, l_evt)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
// jclass GenericModuleConfigurationJPanel_3 extends ActionListener
// jfield GenericModuleConfigurationJPanel_3 jouter
// jouter GenericModuleConfigurationJPanel_3 GenericModuleConfigurationJPanel
func GenericModuleConfigurationJPanel_3__clinit() int64 {
	return 0
	return 0
}
func GenericModuleConfigurationJPanel_3__initFields(this int64) int64 {
	return 0
	return 0
}
func GenericModuleConfigurationJPanel_3__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_GenericModuleConfigurationJPanel_3, jsize_GenericModuleConfigurationJPanel_3)
	_ = this
	GenericModuleConfigurationJPanel_3__uset_jouter(this, p_jouter)
	ActionListener__init_0(this)
	if (jexc != 0) {
		return 0
	}
	GenericModuleConfigurationJPanel_3__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func GenericModuleConfigurationJPanel_3__m_actionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	GenericModuleConfigurationJPanel_3__u_newProfileJButtonActionPerformed_1__hU(this, l_evt)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
// jclass GenericModuleConfigurationJPanel_4 extends ActionListener
// jfield GenericModuleConfigurationJPanel_4 jouter
// jouter GenericModuleConfigurationJPanel_4 GenericModuleConfigurationJPanel
func GenericModuleConfigurationJPanel_4__clinit() int64 {
	return 0
	return 0
}
func GenericModuleConfigurationJPanel_4__initFields(this int64) int64 {
	return 0
	return 0
}
func GenericModuleConfigurationJPanel_4__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_GenericModuleConfigurationJPanel_4, jsize_GenericModuleConfigurationJPanel_4)
	_ = this
	GenericModuleConfigurationJPanel_4__uset_jouter(this, p_jouter)
	ActionListener__init_0(this)
	if (jexc != 0) {
		return 0
	}
	GenericModuleConfigurationJPanel_4__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func GenericModuleConfigurationJPanel_4__m_actionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	GenericModuleConfigurationJPanel_4__u_deleteProfileJButtonActionPerformed_1__hU(this, l_evt)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
// jclass GenericModuleConfigurationJPanel_5 extends ActionListener
// jfield GenericModuleConfigurationJPanel_5 jouter
// jouter GenericModuleConfigurationJPanel_5 GenericModuleConfigurationJPanel
func GenericModuleConfigurationJPanel_5__clinit() int64 {
	return 0
	return 0
}
func GenericModuleConfigurationJPanel_5__initFields(this int64) int64 {
	return 0
	return 0
}
func GenericModuleConfigurationJPanel_5__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_GenericModuleConfigurationJPanel_5, jsize_GenericModuleConfigurationJPanel_5)
	_ = this
	GenericModuleConfigurationJPanel_5__uset_jouter(this, p_jouter)
	ActionListener__init_0(this)
	if (jexc != 0) {
		return 0
	}
	GenericModuleConfigurationJPanel_5__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func GenericModuleConfigurationJPanel_5__m_actionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	GenericModuleConfigurationJPanel_5__u_screenCaptureJRadioButtonActionPerformed_1__hU(this, l_evt)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
// jclass GenericModuleConfigurationJPanel_6 extends ActionListener
// jfield GenericModuleConfigurationJPanel_6 jouter
// jouter GenericModuleConfigurationJPanel_6 GenericModuleConfigurationJPanel
func GenericModuleConfigurationJPanel_6__clinit() int64 {
	return 0
	return 0
}
func GenericModuleConfigurationJPanel_6__initFields(this int64) int64 {
	return 0
	return 0
}
func GenericModuleConfigurationJPanel_6__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_GenericModuleConfigurationJPanel_6, jsize_GenericModuleConfigurationJPanel_6)
	_ = this
	GenericModuleConfigurationJPanel_6__uset_jouter(this, p_jouter)
	ActionListener__init_0(this)
	if (jexc != 0) {
		return 0
	}
	GenericModuleConfigurationJPanel_6__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func GenericModuleConfigurationJPanel_6__m_actionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	GenericModuleConfigurationJPanel_6__u_savedCaptureJRadioButtonActionPerformed_1__hU(this, l_evt)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
// jclass GenericModuleConfigurationJPanel_7 extends ActionListener
// jfield GenericModuleConfigurationJPanel_7 jouter
// jouter GenericModuleConfigurationJPanel_7 GenericModuleConfigurationJPanel
func GenericModuleConfigurationJPanel_7__clinit() int64 {
	return 0
	return 0
}
func GenericModuleConfigurationJPanel_7__initFields(this int64) int64 {
	return 0
	return 0
}
func GenericModuleConfigurationJPanel_7__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_GenericModuleConfigurationJPanel_7, jsize_GenericModuleConfigurationJPanel_7)
	_ = this
	GenericModuleConfigurationJPanel_7__uset_jouter(this, p_jouter)
	ActionListener__init_0(this)
	if (jexc != 0) {
		return 0
	}
	GenericModuleConfigurationJPanel_7__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func GenericModuleConfigurationJPanel_7__m_actionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	GenericModuleConfigurationJPanel_7__u_captureMotionAnalysisJCheckBoxActionPerformed_1__hU(this, l_evt)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
// jclass GenericModuleConfigurationJPanel_8 extends ActionListener
// jfield GenericModuleConfigurationJPanel_8 jouter
// jouter GenericModuleConfigurationJPanel_8 GenericModuleConfigurationJPanel
func GenericModuleConfigurationJPanel_8__clinit() int64 {
	return 0
	return 0
}
func GenericModuleConfigurationJPanel_8__initFields(this int64) int64 {
	return 0
	return 0
}
func GenericModuleConfigurationJPanel_8__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_GenericModuleConfigurationJPanel_8, jsize_GenericModuleConfigurationJPanel_8)
	_ = this
	GenericModuleConfigurationJPanel_8__uset_jouter(this, p_jouter)
	ActionListener__init_0(this)
	if (jexc != 0) {
		return 0
	}
	GenericModuleConfigurationJPanel_8__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func GenericModuleConfigurationJPanel_8__m_actionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	GenericModuleConfigurationJPanel_8__u_captureComparisonJCheckBoxActionPerformed_1__hU(this, l_evt)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_0ee02db9c12b int64 = 0
var jls_2dd67a122068 int64 = 0
var jls_ea6694867861 int64 = 0
var jls_9da40eea39f4 int64 = 0
var jls_a62d464f7d78 int64 = 0
var jls_9ab55eadb266 int64 = 0
var jls_ab0ac645e577 int64 = 0
var jls_d8c342686ae2 int64 = 0
var jls_d04a4ebd8b2f int64 = 0
var jls_5ec8e39e410c int64 = 0
var jls_7e3b6b41c5b3 int64 = 0
var jls_fc577ce5f3be int64 = 0
var jls_febbfa9c7431 int64 = 0
var jls_684484e7d479 int64 = 0
var jls_dd00b3109fa4 int64 = 0
var jls_e6ed40714b8a int64 = 0
var jls_86e80b6e11bb int64 = 0
var jls_ccfedd5d6305 int64 = 0
var jls_1741bf950e3f int64 = 0
var jls_ccc893834000 int64 = 0
var jls_6023c3d6b712 int64 = 0
var jls_85bc4e95970d int64 = 0
var jls_c2fa6318ab5f int64 = 0
var jls_03bff539f9c1 int64 = 0
var jls_49202ad5d432 int64 = 0
var jls_8684cd99e4f4 int64 = 0
var jls_99efebb3db12 int64 = 0
var jls_fad02841d8a4 int64 = 0
var jls_215a7b33e981 int64 = 0
var jls_339c4df098fb int64 = 0
var jls_c199774956bf int64 = 0
var jls_ee2e67cb4df0 int64 = 0
var jls_3efc1d6a843e int64 = 0
var jls_ac7a473cd942 int64 = 0
var jls_619069b0e40f int64 = 0
var jls_efb52f594e8e int64 = 0

