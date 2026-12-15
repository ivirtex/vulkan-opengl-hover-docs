[**VK_KHR_maintenance6**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance6.html) — device extension

## Description

[VK\_KHR\_maintenance6](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance6.html) adds a collection of minor features, none of which would warrant an entire extension of their own.

The new features are as follows:

- [VkBindMemoryStatusKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindMemoryStatusKHR.html) may be included in the `pNext` chain of [VkBindBufferMemoryInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindBufferMemoryInfo.html) and [VkBindImageMemoryInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindImageMemoryInfo.html), allowing applications to identify individual resources for which memory binding failed during calls to [vkBindBufferMemory2](https://docs.vulkan.org/refpages/latest/refpages/source/vkBindBufferMemory2.html) and [vkBindImageMemory2](https://docs.vulkan.org/refpages/latest/refpages/source/vkBindImageMemory2.html).
- A new property `fragmentShadingRateClampCombinerInputs` to indicate if an implementation clamps the inputs to fragment shading rate combiner operations.
- [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html) is allowed to be used when binding an index buffer, instead of a valid [VkBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuffer.html) handle. When the [`nullDescriptor`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-nullDescriptor) feature is enabled, every index fetched results in a value of zero.
- A new property `maxCombinedImageSamplerDescriptorCount` to indicate the maximum number of descriptors needed for sampled images with [Y′CBCR conversion](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#samplers-YCbCr-conversion).
- A new property `blockTexelViewCompatibleMultipleLayers` indicating whether [VK\_IMAGE\_CREATE\_BLOCK\_TEXEL\_VIEW\_COMPATIBLE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html) is allowed to be used with `layerCount` &gt; 1
- `pNext` extensible \*2 versions of all descriptor binding commands.

## New Commands

- [vkCmdBindDescriptorSets2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBindDescriptorSets2KHR.html)
- [vkCmdPushConstants2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdPushConstants2KHR.html)

If [VK\_EXT\_descriptor\_buffer](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_buffer.html) is supported:

- [vkCmdBindDescriptorBufferEmbeddedSamplers2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBindDescriptorBufferEmbeddedSamplers2EXT.html)
- [vkCmdSetDescriptorBufferOffsets2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetDescriptorBufferOffsets2EXT.html)

If [VK\_KHR\_push\_descriptor](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_push_descriptor.html) is supported:

- [vkCmdPushDescriptorSet2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdPushDescriptorSet2KHR.html)
- [vkCmdPushDescriptorSetWithTemplate2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdPushDescriptorSetWithTemplate2KHR.html)

## New Structures

- [VkBindDescriptorSetsInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindDescriptorSetsInfoKHR.html)
- [VkPushConstantsInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPushConstantsInfoKHR.html)
- Extending [VkBindBufferMemoryInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindBufferMemoryInfo.html), [VkBindImageMemoryInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindImageMemoryInfo.html):

  - [VkBindMemoryStatusKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindMemoryStatusKHR.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceMaintenance6FeaturesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMaintenance6FeaturesKHR.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceMaintenance6PropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMaintenance6PropertiesKHR.html)

If [VK\_EXT\_descriptor\_buffer](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_buffer.html) is supported:

- [VkBindDescriptorBufferEmbeddedSamplersInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindDescriptorBufferEmbeddedSamplersInfoEXT.html)
- [VkSetDescriptorBufferOffsetsInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSetDescriptorBufferOffsetsInfoEXT.html)

If [VK\_KHR\_push\_descriptor](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_push_descriptor.html) is supported:

- [VkPushDescriptorSetInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPushDescriptorSetInfoKHR.html)
- [VkPushDescriptorSetWithTemplateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPushDescriptorSetWithTemplateInfoKHR.html)

## New Enum Constants

- `VK_KHR_MAINTENANCE_6_EXTENSION_NAME`
- `VK_KHR_MAINTENANCE_6_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_BIND\_DESCRIPTOR\_SETS\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_BIND\_MEMORY\_STATUS\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_MAINTENANCE\_6\_FEATURES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_MAINTENANCE\_6\_PROPERTIES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PUSH\_CONSTANTS\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

If [VK\_EXT\_descriptor\_buffer](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_buffer.html) is supported:

- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_BIND\_DESCRIPTOR\_BUFFER\_EMBEDDED\_SAMPLERS\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_SET\_DESCRIPTOR\_BUFFER\_OFFSETS\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

If [VK\_KHR\_push\_descriptor](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_push_descriptor.html) is supported:

- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PUSH\_DESCRIPTOR\_SET\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PUSH\_DESCRIPTOR\_SET\_WITH\_TEMPLATE\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

## Promotion to Vulkan 1.4

Functionality in this extension is included in core Vulkan 1.4 with the KHR suffix omitted. The original type, enum, and command names are still available as aliases of the core functionality.
