[**VK_KHR_device_address_commands**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_device_address_commands.html) — device extension

## Description

This extension enables applications to use device addresses in place of buffer objects for most functionality.

## New Commands

- [vkCmdBindIndexBuffer3KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBindIndexBuffer3KHR.html)
- [vkCmdBindVertexBuffers3KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBindVertexBuffers3KHR.html)
- [vkCmdCopyImageToMemoryKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyImageToMemoryKHR.html)
- [vkCmdCopyMemoryKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyMemoryKHR.html)
- [vkCmdCopyMemoryToImageKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyMemoryToImageKHR.html)
- [vkCmdCopyQueryPoolResultsToMemoryKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyQueryPoolResultsToMemoryKHR.html)
- [vkCmdDispatchIndirect2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDispatchIndirect2KHR.html)
- [vkCmdDrawIndexedIndirect2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawIndexedIndirect2KHR.html)
- [vkCmdDrawIndirect2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawIndirect2KHR.html)
- [vkCmdFillMemoryKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdFillMemoryKHR.html)
- [vkCmdUpdateMemoryKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdUpdateMemoryKHR.html)

If [VK\_KHR\_draw\_indirect\_count](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_draw_indirect_count.html) or [Vulkan Version 1.2](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.2) and [VK\_EXT\_mesh\_shader](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_mesh_shader.html) is supported:

- [vkCmdDrawMeshTasksIndirectCount2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawMeshTasksIndirectCount2EXT.html)

If [VK\_AMD\_buffer\_marker](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMD_buffer_marker.html) is supported:

- [vkCmdWriteMarkerToMemoryAMD](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWriteMarkerToMemoryAMD.html)

If [VK\_EXT\_conditional\_rendering](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_conditional_rendering.html) is supported:

- [vkCmdBeginConditionalRendering2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginConditionalRendering2EXT.html)

If [VK\_EXT\_mesh\_shader](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_mesh_shader.html) is supported:

- [vkCmdDrawMeshTasksIndirect2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawMeshTasksIndirect2EXT.html)

If [VK\_EXT\_transform\_feedback](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_transform_feedback.html) is supported:

- [vkCmdBeginTransformFeedback2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginTransformFeedback2EXT.html)
- [vkCmdBindTransformFeedbackBuffers2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBindTransformFeedbackBuffers2EXT.html)
- [vkCmdDrawIndirectByteCount2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawIndirectByteCount2EXT.html)
- [vkCmdEndTransformFeedback2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdEndTransformFeedback2EXT.html)

If [VK\_KHR\_acceleration\_structure](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_acceleration_structure.html) is supported:

- [vkCreateAccelerationStructure2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateAccelerationStructure2KHR.html)

If [VK\_KHR\_draw\_indirect\_count](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_draw_indirect_count.html) or [Vulkan Version 1.2](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.2) is supported:

- [vkCmdDrawIndexedIndirectCount2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawIndexedIndirectCount2KHR.html)
- [vkCmdDrawIndirectCount2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawIndirectCount2KHR.html)

## New Structures

- [VkBindIndexBuffer3InfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindIndexBuffer3InfoKHR.html)
- [VkBindVertexBuffer3InfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindVertexBuffer3InfoKHR.html)
- [VkCopyDeviceMemoryImageInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyDeviceMemoryImageInfoKHR.html)
- [VkCopyDeviceMemoryInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyDeviceMemoryInfoKHR.html)
- [VkDeviceAddressRangeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddressRangeKHR.html)
- [VkDeviceMemoryCopyKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemoryCopyKHR.html)
- [VkDeviceMemoryImageCopyKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemoryImageCopyKHR.html)
- [VkDispatchIndirect2InfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDispatchIndirect2InfoKHR.html)
- [VkDrawIndirect2InfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDrawIndirect2InfoKHR.html)
- [VkDrawIndirectCount2InfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDrawIndirectCount2InfoKHR.html)
- [VkMemoryRangeBarrierKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryRangeBarrierKHR.html)
- [VkStridedDeviceAddressRangeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStridedDeviceAddressRangeKHR.html)
- Extending [VkDependencyInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDependencyInfo.html):

  - [VkMemoryRangeBarriersInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryRangeBarriersInfoKHR.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceDeviceAddressCommandsFeaturesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDeviceAddressCommandsFeaturesKHR.html)

If [VK\_AMD\_buffer\_marker](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMD_buffer_marker.html) is supported:

- [VkMemoryMarkerInfoAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryMarkerInfoAMD.html)

If [VK\_EXT\_conditional\_rendering](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_conditional_rendering.html) is supported:

- [VkConditionalRenderingBeginInfo2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkConditionalRenderingBeginInfo2EXT.html)

If [VK\_EXT\_transform\_feedback](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_transform_feedback.html) is supported:

- [VkBindTransformFeedbackBuffer2InfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindTransformFeedbackBuffer2InfoEXT.html)

If [VK\_KHR\_acceleration\_structure](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_acceleration_structure.html) is supported:

- [VkAccelerationStructureCreateInfo2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureCreateInfo2KHR.html)

## New Enums

- [VkAddressCommandFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAddressCommandFlagBitsKHR.html)

## New Bitmasks

- [VkAddressCommandFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAddressCommandFlagsKHR.html)

## New Enum Constants

- `VK_KHR_DEVICE_ADDRESS_COMMANDS_EXTENSION_NAME`
- `VK_KHR_DEVICE_ADDRESS_COMMANDS_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_BIND\_INDEX\_BUFFER\_3\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_BIND\_VERTEX\_BUFFER\_3\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_COPY\_DEVICE\_MEMORY\_IMAGE\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_COPY\_DEVICE\_MEMORY\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DEVICE\_MEMORY\_COPY\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DEVICE\_MEMORY\_IMAGE\_COPY\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DISPATCH\_INDIRECT\_2\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DRAW\_INDIRECT\_2\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DRAW\_INDIRECT\_COUNT\_2\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_MEMORY\_RANGE\_BARRIERS\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_MEMORY\_RANGE\_BARRIER\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_DEVICE\_ADDRESS\_COMMANDS\_FEATURES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

If [VK\_AMD\_buffer\_marker](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMD_buffer_marker.html) is supported:

- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_MEMORY\_MARKER\_INFO\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

If [VK\_EXT\_conditional\_rendering](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_conditional_rendering.html) is supported:

- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_CONDITIONAL\_RENDERING\_BEGIN\_INFO\_2\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

If [VK\_EXT\_transform\_feedback](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_transform_feedback.html) is supported:

- Extending [VkAddressCommandFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAddressCommandFlagBitsKHR.html):

  - [VK\_ADDRESS\_COMMAND\_TRANSFORM\_FEEDBACK\_BUFFER\_USAGE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAddressCommandFlagBitsKHR.html)
  - [VK\_ADDRESS\_COMMAND\_UNKNOWN\_TRANSFORM\_FEEDBACK\_BUFFER\_USAGE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAddressCommandFlagBitsKHR.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_BIND\_TRANSFORM\_FEEDBACK\_BUFFER\_2\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

If [VK\_KHR\_acceleration\_structure](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_acceleration_structure.html) is supported:

- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_ACCELERATION\_STRUCTURE\_CREATE\_INFO\_2\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
