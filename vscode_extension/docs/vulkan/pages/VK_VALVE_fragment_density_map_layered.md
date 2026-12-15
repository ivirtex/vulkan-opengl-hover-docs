[**VK_VALVE_fragment_density_map_layered**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VALVE_fragment_density_map_layered.html) — device extension

## Description

This extension enables the use of layered fragment density maps.

## New Structures

- Extending [VkGraphicsPipelineCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineCreateInfo.html):

  - [VkPipelineFragmentDensityMapLayeredCreateInfoVALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineFragmentDensityMapLayeredCreateInfoVALVE.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceFragmentDensityMapLayeredFeaturesVALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFragmentDensityMapLayeredFeaturesVALVE.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceFragmentDensityMapLayeredPropertiesVALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFragmentDensityMapLayeredPropertiesVALVE.html)

## New Enum Constants

- `VK_VALVE_FRAGMENT_DENSITY_MAP_LAYERED_EXTENSION_NAME`
- `VK_VALVE_FRAGMENT_DENSITY_MAP_LAYERED_SPEC_VERSION`
- Extending [VkPipelineCreateFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2.html):

  - [VK\_PIPELINE\_CREATE\_2\_PER\_LAYER\_FRAGMENT\_DENSITY\_BIT\_VALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html)
- Extending [VkRenderingFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingFlagBits.html):

  - [VK\_RENDERING\_PER\_LAYER\_FRAGMENT\_DENSITY\_BIT\_VALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingFlagBitsKHR.html)
- Extending [VkRenderPassCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassCreateFlagBits.html):

  - [VK\_RENDER\_PASS\_CREATE\_PER\_LAYER\_FRAGMENT\_DENSITY\_BIT\_VALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassCreateFlagBits.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_FRAGMENT\_DENSITY\_MAP\_LAYERED\_FEATURES\_VALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_FRAGMENT\_DENSITY\_MAP\_LAYERED\_PROPERTIES\_VALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PIPELINE\_FRAGMENT\_DENSITY\_MAP\_LAYERED\_CREATE\_INFO\_VALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
