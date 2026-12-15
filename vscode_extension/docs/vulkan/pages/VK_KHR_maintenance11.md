[**VK_KHR_maintenance11**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance11.html) — device extension

## Description

[VK\_KHR\_maintenance11](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance11.html) adds a collection of minor features, none of which would warrant an entire extension of their own.

The new features are as follows:

- Add D3D compatibility for mismatch between `Arrayed` in shaders and the arrayness of the underlying descriptor when the descriptor contains a single array layer
- Clarify the pipeline depth clipping state when the pipeline is created without [VK\_DYNAMIC\_STATE\_DEPTH\_CLIP\_ENABLE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html) being set and the [VkPipelineRasterizationDepthClipStateCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRasterizationDepthClipStateCreateInfoEXT.html) struct is not present
- Add [VK\_SHADER\_CREATE\_INDEPENDENT\_SETS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderCreateFlagBitsEXT.html) to enable shader object functionality to mimic [VK\_PIPELINE\_LAYOUT\_CREATE\_INDEPENDENT\_SETS\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineLayoutCreateFlagBits.html) used for graphics pipeline libraries, including a new pipeline layout creation flag [VK\_PIPELINE\_LAYOUT\_CREATE\_NO\_TASK\_SHADER\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineLayoutCreateFlagBits.html) to ensure pipeline layouts used with shader objects also created with [VK\_SHADER\_CREATE\_NO\_TASK\_SHADER\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderCreateFlagBitsEXT.html) to be compatible
- Allow `queueFamilyIndexCount` of 1 in [VkBufferCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCreateInfo.html), [VkPhysicalDeviceImageDrmFormatModifierInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceImageDrmFormatModifierInfoEXT.html), [VkTensorCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorCreateInfoARM.html), and [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html), when `sharingMode` is [VK\_SHARING\_MODE\_CONCURRENT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSharingMode.html).
- Require `minImageTransferGranularity` to be (1,1,1) even on transfer-only queues and add `optimalImageTransferGranularity` queue family property to communicate the performance bump for copies not aligned to the optimal granularity.
- When copying between a buffer and an image on a transfer-only queue, do not require `bufferOffset` to be a multiple of 4.

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceMaintenance11FeaturesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMaintenance11FeaturesKHR.html)
- Extending [VkQueueFamilyProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFamilyProperties2.html):

  - [VkQueueFamilyOptimalImageTransferGranularityPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFamilyOptimalImageTransferGranularityPropertiesKHR.html)

## New Enum Constants

- `VK_KHR_MAINTENANCE_11_EXTENSION_NAME`
- `VK_KHR_MAINTENANCE_11_SPEC_VERSION`
- Extending [VkImageCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html):

  - [VK\_IMAGE\_CREATE\_ALIAS\_SINGLE\_LAYER\_DESCRIPTOR\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_MAINTENANCE\_11\_FEATURES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_QUEUE\_FAMILY\_OPTIMAL\_IMAGE\_TRANSFER\_GRANULARITY\_PROPERTIES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

If [VK\_EXT\_shader\_object](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_shader_object.html) is supported:

- Extending [VkPipelineLayoutCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineLayoutCreateFlagBits.html):

  - [VK\_PIPELINE\_LAYOUT\_CREATE\_INDEPENDENT\_SETS\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineLayoutCreateFlagBits.html)
- Extending [VkShaderCreateFlagBitsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderCreateFlagBitsEXT.html):

  - [VK\_SHADER\_CREATE\_INDEPENDENT\_SETS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderCreateFlagBitsEXT.html)

If [VK\_EXT\_shader\_object](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_shader_object.html) and [VK\_EXT\_mesh\_shader](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_mesh_shader.html) or [VK\_NV\_mesh\_shader](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_mesh_shader.html) is supported:

- Extending [VkPipelineLayoutCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineLayoutCreateFlagBits.html):

  - [VK\_PIPELINE\_LAYOUT\_CREATE\_NO\_TASK\_SHADER\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineLayoutCreateFlagBits.html)

If [VK\_KHR\_extended\_flags](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_extended_flags.html) is supported:

- Extending [VkImageCreateFlagBits2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits2KHR.html):

  - [VK\_IMAGE\_CREATE\_2\_ALIAS\_SINGLE\_LAYER\_DESCRIPTOR\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits2KHR.html)
