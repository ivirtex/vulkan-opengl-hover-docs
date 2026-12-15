[**VK_EXT_extended_dynamic_state3**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_extended_dynamic_state3.html) — device extension

## Description

This extension adds almost all of the remaining pipeline state as dynamic state to help applications further reduce the number of monolithic pipelines they need to create and bind.

## New Commands

- [vkCmdSetAlphaToCoverageEnableEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetAlphaToCoverageEnableEXT.html)
- [vkCmdSetAlphaToOneEnableEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetAlphaToOneEnableEXT.html)
- [vkCmdSetColorBlendEnableEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetColorBlendEnableEXT.html)
- [vkCmdSetColorBlendEquationEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetColorBlendEquationEXT.html)
- [vkCmdSetColorWriteMaskEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetColorWriteMaskEXT.html)
- [vkCmdSetDepthClampEnableEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetDepthClampEnableEXT.html)
- [vkCmdSetLogicOpEnableEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetLogicOpEnableEXT.html)
- [vkCmdSetPolygonModeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetPolygonModeEXT.html)
- [vkCmdSetRasterizationSamplesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetRasterizationSamplesEXT.html)
- [vkCmdSetSampleMaskEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetSampleMaskEXT.html)

If [VK\_EXT\_blend\_operation\_advanced](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_blend_operation_advanced.html) is supported:

- [vkCmdSetColorBlendAdvancedEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetColorBlendAdvancedEXT.html)

If [VK\_EXT\_conservative\_rasterization](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_conservative_rasterization.html) is supported:

- [vkCmdSetConservativeRasterizationModeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetConservativeRasterizationModeEXT.html)
- [vkCmdSetExtraPrimitiveOverestimationSizeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetExtraPrimitiveOverestimationSizeEXT.html)

If [VK\_EXT\_depth\_clip\_control](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_depth_clip_control.html) is supported:

- [vkCmdSetDepthClipNegativeOneToOneEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetDepthClipNegativeOneToOneEXT.html)

If [VK\_EXT\_depth\_clip\_enable](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_depth_clip_enable.html) is supported:

- [vkCmdSetDepthClipEnableEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetDepthClipEnableEXT.html)

If [VK\_EXT\_provoking\_vertex](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_provoking_vertex.html) is supported:

- [vkCmdSetProvokingVertexModeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetProvokingVertexModeEXT.html)

If [VK\_EXT\_sample\_locations](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_sample_locations.html) is supported:

- [vkCmdSetSampleLocationsEnableEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetSampleLocationsEnableEXT.html)

If [VK\_EXT\_transform\_feedback](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_transform_feedback.html) is supported:

- [vkCmdSetRasterizationStreamEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetRasterizationStreamEXT.html)

If [VK\_KHR\_maintenance2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance2.html) or [Vulkan Version 1.1](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.1) is supported:

- [vkCmdSetTessellationDomainOriginEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetTessellationDomainOriginEXT.html)

If [VK\_NV\_clip\_space\_w\_scaling](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_clip_space_w_scaling.html) is supported:

- [vkCmdSetViewportWScalingEnableNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetViewportWScalingEnableNV.html)

If [VK\_NV\_coverage\_reduction\_mode](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_coverage_reduction_mode.html) is supported:

- [vkCmdSetCoverageReductionModeNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetCoverageReductionModeNV.html)

If [VK\_NV\_fragment\_coverage\_to\_color](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_fragment_coverage_to_color.html) is supported:

- [vkCmdSetCoverageToColorEnableNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetCoverageToColorEnableNV.html)
- [vkCmdSetCoverageToColorLocationNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetCoverageToColorLocationNV.html)

If [VK\_NV\_framebuffer\_mixed\_samples](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_framebuffer_mixed_samples.html) is supported:

- [vkCmdSetCoverageModulationModeNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetCoverageModulationModeNV.html)
- [vkCmdSetCoverageModulationTableEnableNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetCoverageModulationTableEnableNV.html)
- [vkCmdSetCoverageModulationTableNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetCoverageModulationTableNV.html)

If [VK\_NV\_representative\_fragment\_test](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_representative_fragment_test.html) is supported:

- [vkCmdSetRepresentativeFragmentTestEnableNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetRepresentativeFragmentTestEnableNV.html)

If [VK\_NV\_shading\_rate\_image](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_shading_rate_image.html) is supported:

- [vkCmdSetShadingRateImageEnableNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetShadingRateImageEnableNV.html)

If [VK\_NV\_viewport\_swizzle](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_viewport_swizzle.html) is supported:

- [vkCmdSetViewportSwizzleNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetViewportSwizzleNV.html)

If [Vulkan Version 1.4](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.4) or [VK\_KHR\_line\_rasterization](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_line_rasterization.html) or [VK\_EXT\_line\_rasterization](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_line_rasterization.html) is supported:

- [vkCmdSetLineRasterizationModeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetLineRasterizationModeEXT.html)
- [vkCmdSetLineStippleEnableEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetLineStippleEnableEXT.html)

## New Structures

- [VkColorBlendAdvancedEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkColorBlendAdvancedEXT.html)
- [VkColorBlendEquationEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkColorBlendEquationEXT.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceExtendedDynamicState3FeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceExtendedDynamicState3FeaturesEXT.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceExtendedDynamicState3PropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceExtendedDynamicState3PropertiesEXT.html)

## New Enum Constants

- `VK_EXT_EXTENDED_DYNAMIC_STATE_3_EXTENSION_NAME`
- `VK_EXT_EXTENDED_DYNAMIC_STATE_3_SPEC_VERSION`
- Extending [VkDynamicState](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html):

  - [VK\_DYNAMIC\_STATE\_ALPHA\_TO\_COVERAGE\_ENABLE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
  - [VK\_DYNAMIC\_STATE\_ALPHA\_TO\_ONE\_ENABLE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
  - [VK\_DYNAMIC\_STATE\_COLOR\_BLEND\_ENABLE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
  - [VK\_DYNAMIC\_STATE\_COLOR\_BLEND\_EQUATION\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
  - [VK\_DYNAMIC\_STATE\_COLOR\_WRITE\_MASK\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
  - [VK\_DYNAMIC\_STATE\_DEPTH\_CLAMP\_ENABLE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
  - [VK\_DYNAMIC\_STATE\_LOGIC\_OP\_ENABLE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
  - [VK\_DYNAMIC\_STATE\_POLYGON\_MODE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
  - [VK\_DYNAMIC\_STATE\_RASTERIZATION\_SAMPLES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
  - [VK\_DYNAMIC\_STATE\_SAMPLE\_MASK\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_EXTENDED\_DYNAMIC\_STATE\_3\_FEATURES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_EXTENDED\_DYNAMIC\_STATE\_3\_PROPERTIES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

If [VK\_EXT\_blend\_operation\_advanced](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_blend_operation_advanced.html) is supported:

- Extending [VkDynamicState](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html):

  - [VK\_DYNAMIC\_STATE\_COLOR\_BLEND\_ADVANCED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)

If [VK\_EXT\_conservative\_rasterization](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_conservative_rasterization.html) is supported:

- Extending [VkDynamicState](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html):

  - [VK\_DYNAMIC\_STATE\_CONSERVATIVE\_RASTERIZATION\_MODE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
  - [VK\_DYNAMIC\_STATE\_EXTRA\_PRIMITIVE\_OVERESTIMATION\_SIZE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)

If [VK\_EXT\_depth\_clip\_control](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_depth_clip_control.html) is supported:

- Extending [VkDynamicState](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html):

  - [VK\_DYNAMIC\_STATE\_DEPTH\_CLIP\_NEGATIVE\_ONE\_TO\_ONE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)

If [VK\_EXT\_depth\_clip\_enable](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_depth_clip_enable.html) is supported:

- Extending [VkDynamicState](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html):

  - [VK\_DYNAMIC\_STATE\_DEPTH\_CLIP\_ENABLE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)

If [VK\_EXT\_provoking\_vertex](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_provoking_vertex.html) is supported:

- Extending [VkDynamicState](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html):

  - [VK\_DYNAMIC\_STATE\_PROVOKING\_VERTEX\_MODE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)

If [VK\_EXT\_sample\_locations](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_sample_locations.html) is supported:

- Extending [VkDynamicState](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html):

  - [VK\_DYNAMIC\_STATE\_SAMPLE\_LOCATIONS\_ENABLE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)

If [VK\_EXT\_transform\_feedback](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_transform_feedback.html) is supported:

- Extending [VkDynamicState](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html):

  - [VK\_DYNAMIC\_STATE\_RASTERIZATION\_STREAM\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)

If [VK\_KHR\_maintenance2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance2.html) or [Vulkan Version 1.1](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.1) is supported:

- Extending [VkDynamicState](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html):

  - [VK\_DYNAMIC\_STATE\_TESSELLATION\_DOMAIN\_ORIGIN\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)

If [VK\_NV\_clip\_space\_w\_scaling](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_clip_space_w_scaling.html) is supported:

- Extending [VkDynamicState](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html):

  - [VK\_DYNAMIC\_STATE\_VIEWPORT\_W\_SCALING\_ENABLE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)

If [VK\_NV\_coverage\_reduction\_mode](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_coverage_reduction_mode.html) is supported:

- Extending [VkDynamicState](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html):

  - [VK\_DYNAMIC\_STATE\_COVERAGE\_REDUCTION\_MODE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)

If [VK\_NV\_fragment\_coverage\_to\_color](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_fragment_coverage_to_color.html) is supported:

- Extending [VkDynamicState](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html):

  - [VK\_DYNAMIC\_STATE\_COVERAGE\_TO\_COLOR\_ENABLE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
  - [VK\_DYNAMIC\_STATE\_COVERAGE\_TO\_COLOR\_LOCATION\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)

If [VK\_NV\_framebuffer\_mixed\_samples](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_framebuffer_mixed_samples.html) is supported:

- Extending [VkDynamicState](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html):

  - [VK\_DYNAMIC\_STATE\_COVERAGE\_MODULATION\_MODE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
  - [VK\_DYNAMIC\_STATE\_COVERAGE\_MODULATION\_TABLE\_ENABLE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
  - [VK\_DYNAMIC\_STATE\_COVERAGE\_MODULATION\_TABLE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)

If [VK\_NV\_representative\_fragment\_test](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_representative_fragment_test.html) is supported:

- Extending [VkDynamicState](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html):

  - [VK\_DYNAMIC\_STATE\_REPRESENTATIVE\_FRAGMENT\_TEST\_ENABLE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)

If [VK\_NV\_shading\_rate\_image](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_shading_rate_image.html) is supported:

- Extending [VkDynamicState](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html):

  - [VK\_DYNAMIC\_STATE\_SHADING\_RATE\_IMAGE\_ENABLE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)

If [VK\_NV\_viewport\_swizzle](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_viewport_swizzle.html) is supported:

- Extending [VkDynamicState](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html):

  - [VK\_DYNAMIC\_STATE\_VIEWPORT\_SWIZZLE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)

If [Vulkan Version 1.4](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.4) or [VK\_KHR\_line\_rasterization](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_line_rasterization.html) or [VK\_EXT\_line\_rasterization](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_line_rasterization.html) is supported:

- Extending [VkDynamicState](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html):

  - [VK\_DYNAMIC\_STATE\_LINE\_RASTERIZATION\_MODE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
  - [VK\_DYNAMIC\_STATE\_LINE\_STIPPLE\_ENABLE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
