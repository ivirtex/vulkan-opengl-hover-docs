[**VK_KHR_synchronization2**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_synchronization2.html) — device extension

## Description

This extension modifies the original core synchronization APIs to simplify the interface and improve usability of these APIs. It also adds new pipeline stage and access flag types that extend into the 64-bit range, as we have run out within the 32-bit range. The new flags are identical to the old values within the 32-bit range, with new stages and bits beyond that.

Pipeline stages and access flags are now specified together in memory barrier structures, making the connection between the two more obvious. Additionally, scoping the pipeline stages into the barrier structs allows the use of the `MEMORY_READ` and `MEMORY_WRITE` flags without sacrificing precision. The per-stage access flags should be used to disambiguate specific accesses in a given stage or set of stages - for instance, between uniform reads and sampling operations.

Layout transitions have been simplified as well; rather than requiring a different set of layouts for depth/stencil/color attachments, there are generic [VK\_IMAGE\_LAYOUT\_ATTACHMENT\_OPTIMAL\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html) and [VK\_IMAGE\_LAYOUT\_READ\_ONLY\_OPTIMAL\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html) layouts which are contextually applied based on the image format. For example, for a depth format image, [VK\_IMAGE\_LAYOUT\_READ\_ONLY\_OPTIMAL\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html) is equivalent to [VK\_IMAGE\_LAYOUT\_DEPTH\_READ\_ONLY\_OPTIMAL\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html). [VK\_IMAGE\_LAYOUT\_READ\_ONLY\_OPTIMAL\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html) also functionally replaces [VK\_IMAGE\_LAYOUT\_SHADER\_READ\_ONLY\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html).

Events are now more efficient, because they include memory dependency information when you set them on the device. Previously, this information was only known when waiting on an event, so the dependencies could not be satisfied until the wait occurred. That sometimes meant stalling the pipeline when the wait occurred. The new API provides enough information for implementations to satisfy these dependencies in parallel with other tasks.

Queue submission has been changed to wrap command buffers and semaphores in extensible structures, which incorporate changes from Vulkan 1.1, `VK_KHR_device_group`, and `VK_KHR_timeline_semaphore`. This also adds a pipeline stage to the semaphore signal operation, mirroring the existing pipeline stage specification for wait operations.

Other miscellaneous changes include:

- Events can now be specified as interacting only with the device, allowing more efficient access to the underlying object.
- Image memory barriers that do not perform an image layout transition can be specified by setting `oldLayout` equal to `newLayout`.

  - E.g. the old and new layout can both be set to [VK\_IMAGE\_LAYOUT\_UNDEFINED](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), without discarding data in the image.
- Queue family ownership transfer parameters are simplified in some cases.
- Extensions with commands or functions with a [VkPipelineStageFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlags.html) or [VkPipelineStageFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) parameter have had those APIs replaced with equivalents using [VkPipelineStageFlags2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlags2KHR.html).
- The new event and barrier interfaces are now more extensible for future changes.
- Relevant pipeline stage masks can now be specified as empty with the new [VK\_PIPELINE\_STAGE\_NONE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) and [VK\_PIPELINE\_STAGE\_2\_NONE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) values.
- [VkMemoryBarrier2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryBarrier2KHR.html) can be chained to [VkSubpassDependency2](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassDependency2.html), overriding the original 32-bit stage and access masks.

## New Base Types

- [VkFlags64](https://docs.vulkan.org/refpages/latest/refpages/source/VkFlags64.html)

## New Commands

- [vkCmdPipelineBarrier2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdPipelineBarrier2KHR.html)
- [vkCmdResetEvent2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdResetEvent2KHR.html)
- [vkCmdSetEvent2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetEvent2KHR.html)
- [vkCmdWaitEvents2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWaitEvents2KHR.html)
- [vkCmdWriteTimestamp2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWriteTimestamp2KHR.html)
- [vkQueueSubmit2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkQueueSubmit2KHR.html)

## New Structures

- [VkBufferMemoryBarrier2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferMemoryBarrier2KHR.html)
- [VkCommandBufferSubmitInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferSubmitInfoKHR.html)
- [VkDependencyInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDependencyInfoKHR.html)
- [VkImageMemoryBarrier2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageMemoryBarrier2KHR.html)
- [VkSemaphoreSubmitInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreSubmitInfoKHR.html)
- [VkSubmitInfo2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubmitInfo2KHR.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceSynchronization2FeaturesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSynchronization2FeaturesKHR.html)
- Extending [VkSubpassDependency2](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassDependency2.html):

  - [VkMemoryBarrier2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryBarrier2KHR.html)

## New Enums

- [VkAccessFlagBits2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html)
- [VkPipelineStageFlagBits2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html)
- [VkSubmitFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubmitFlagBitsKHR.html)

## New Bitmasks

- [VkAccessFlags2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlags2KHR.html)
- [VkPipelineStageFlags2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlags2KHR.html)
- [VkSubmitFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubmitFlagsKHR.html)

## New Enum Constants

- `VK_KHR_SYNCHRONIZATION_2_EXTENSION_NAME`
- `VK_KHR_SYNCHRONIZATION_2_SPEC_VERSION`
- Extending [VkAccessFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html):

  - [VK\_ACCESS\_NONE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html)
- Extending [VkAccessFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2.html):

  - [VK\_ACCESS\_2\_COLOR\_ATTACHMENT\_READ\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html)
  - [VK\_ACCESS\_2\_COLOR\_ATTACHMENT\_WRITE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html)
  - [VK\_ACCESS\_2\_DEPTH\_STENCIL\_ATTACHMENT\_READ\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html)
  - [VK\_ACCESS\_2\_DEPTH\_STENCIL\_ATTACHMENT\_WRITE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html)
  - [VK\_ACCESS\_2\_HOST\_READ\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html)
  - [VK\_ACCESS\_2\_HOST\_WRITE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html)
  - [VK\_ACCESS\_2\_INDEX\_READ\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html)
  - [VK\_ACCESS\_2\_INDIRECT\_COMMAND\_READ\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html)
  - [VK\_ACCESS\_2\_INPUT\_ATTACHMENT\_READ\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html)
  - [VK\_ACCESS\_2\_MEMORY\_READ\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html)
  - [VK\_ACCESS\_2\_MEMORY\_WRITE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html)
  - [VK\_ACCESS\_2\_NONE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html)
  - [VK\_ACCESS\_2\_SHADER\_READ\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html)
  - [VK\_ACCESS\_2\_SHADER\_SAMPLED\_READ\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html)
  - [VK\_ACCESS\_2\_SHADER\_STORAGE\_READ\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html)
  - [VK\_ACCESS\_2\_SHADER\_STORAGE\_WRITE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html)
  - [VK\_ACCESS\_2\_SHADER\_WRITE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html)
  - [VK\_ACCESS\_2\_TRANSFER\_READ\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html)
  - [VK\_ACCESS\_2\_TRANSFER\_WRITE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html)
  - [VK\_ACCESS\_2\_UNIFORM\_READ\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html)
  - [VK\_ACCESS\_2\_VERTEX\_ATTRIBUTE\_READ\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html)
- Extending [VkEventCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkEventCreateFlagBits.html):

  - [VK\_EVENT\_CREATE\_DEVICE\_ONLY\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkEventCreateFlagBits.html)
- Extending [VkImageLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html):

  - [VK\_IMAGE\_LAYOUT\_ATTACHMENT\_OPTIMAL\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html)
  - [VK\_IMAGE\_LAYOUT\_READ\_ONLY\_OPTIMAL\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html)
- Extending [VkPipelineStageFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html):

  - [VK\_PIPELINE\_STAGE\_NONE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html)
- Extending [VkPipelineStageFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2.html):

  - [VK\_PIPELINE\_STAGE\_2\_ALL\_COMMANDS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html)
  - [VK\_PIPELINE\_STAGE\_2\_ALL\_GRAPHICS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html)
  - [VK\_PIPELINE\_STAGE\_2\_ALL\_TRANSFER\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html)
  - [VK\_PIPELINE\_STAGE\_2\_BLIT\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html)
  - [VK\_PIPELINE\_STAGE\_2\_BOTTOM\_OF\_PIPE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html)
  - [VK\_PIPELINE\_STAGE\_2\_CLEAR\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html)
  - [VK\_PIPELINE\_STAGE\_2\_COLOR\_ATTACHMENT\_OUTPUT\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html)
  - [VK\_PIPELINE\_STAGE\_2\_COMPUTE\_SHADER\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html)
  - [VK\_PIPELINE\_STAGE\_2\_COPY\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html)
  - [VK\_PIPELINE\_STAGE\_2\_DRAW\_INDIRECT\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html)
  - [VK\_PIPELINE\_STAGE\_2\_EARLY\_FRAGMENT\_TESTS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html)
  - [VK\_PIPELINE\_STAGE\_2\_FRAGMENT\_SHADER\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html)
  - [VK\_PIPELINE\_STAGE\_2\_GEOMETRY\_SHADER\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html)
  - [VK\_PIPELINE\_STAGE\_2\_HOST\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html)
  - [VK\_PIPELINE\_STAGE\_2\_INDEX\_INPUT\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html)
  - [VK\_PIPELINE\_STAGE\_2\_LATE\_FRAGMENT\_TESTS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html)
  - [VK\_PIPELINE\_STAGE\_2\_NONE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html)
  - [VK\_PIPELINE\_STAGE\_2\_PRE\_RASTERIZATION\_SHADERS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html)
  - [VK\_PIPELINE\_STAGE\_2\_RESOLVE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html)
  - [VK\_PIPELINE\_STAGE\_2\_TESSELLATION\_CONTROL\_SHADER\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html)
  - [VK\_PIPELINE\_STAGE\_2\_TESSELLATION\_EVALUATION\_SHADER\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html)
  - [VK\_PIPELINE\_STAGE\_2\_TOP\_OF\_PIPE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html)
  - [VK\_PIPELINE\_STAGE\_2\_TRANSFER\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html)
  - [VK\_PIPELINE\_STAGE\_2\_VERTEX\_ATTRIBUTE\_INPUT\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html)
  - [VK\_PIPELINE\_STAGE\_2\_VERTEX\_INPUT\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html)
  - [VK\_PIPELINE\_STAGE\_2\_VERTEX\_SHADER\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_BUFFER\_MEMORY\_BARRIER\_2\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_COMMAND\_BUFFER\_SUBMIT\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DEPENDENCY\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_IMAGE\_MEMORY\_BARRIER\_2\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_MEMORY\_BARRIER\_2\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_SYNCHRONIZATION\_2\_FEATURES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_SEMAPHORE\_SUBMIT\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_SUBMIT\_INFO\_2\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
- Extending [VkSubmitFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubmitFlagBits.html):

  - [VK\_SUBMIT\_PROTECTED\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubmitFlagBitsKHR.html)

If [VK\_EXT\_blend\_operation\_advanced](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_blend_operation_advanced.html) is supported:

- Extending [VkAccessFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2.html):

  - [VK\_ACCESS\_2\_COLOR\_ATTACHMENT\_READ\_NONCOHERENT\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html)

If [VK\_EXT\_conditional\_rendering](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_conditional_rendering.html) is supported:

- Extending [VkAccessFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2.html):

  - [VK\_ACCESS\_2\_CONDITIONAL\_RENDERING\_READ\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html)
- Extending [VkPipelineStageFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2.html):

  - [VK\_PIPELINE\_STAGE\_2\_CONDITIONAL\_RENDERING\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html)

If [VK\_EXT\_device\_generated\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_device_generated_commands.html) is supported:

- Extending [VkAccessFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2.html):

  - [VK\_ACCESS\_2\_COMMAND\_PREPROCESS\_READ\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html)
  - [VK\_ACCESS\_2\_COMMAND\_PREPROCESS\_WRITE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html)
- Extending [VkPipelineStageFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2.html):

  - [VK\_PIPELINE\_STAGE\_2\_COMMAND\_PREPROCESS\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html)

If [VK\_EXT\_fragment\_density\_map](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_fragment_density_map.html) is supported:

- Extending [VkAccessFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2.html):

  - [VK\_ACCESS\_2\_FRAGMENT\_DENSITY\_MAP\_READ\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html)
- Extending [VkPipelineStageFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2.html):

  - [VK\_PIPELINE\_STAGE\_2\_FRAGMENT\_DENSITY\_PROCESS\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html)

If [VK\_EXT\_mesh\_shader](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_mesh_shader.html) is supported:

- Extending [VkPipelineStageFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2.html):

  - [VK\_PIPELINE\_STAGE\_2\_MESH\_SHADER\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html)
  - [VK\_PIPELINE\_STAGE\_2\_TASK\_SHADER\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html)

If [VK\_EXT\_transform\_feedback](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_transform_feedback.html) is supported:

- Extending [VkAccessFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2.html):

  - [VK\_ACCESS\_2\_TRANSFORM\_FEEDBACK\_COUNTER\_READ\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html)
  - [VK\_ACCESS\_2\_TRANSFORM\_FEEDBACK\_COUNTER\_WRITE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html)
  - [VK\_ACCESS\_2\_TRANSFORM\_FEEDBACK\_WRITE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html)
- Extending [VkPipelineStageFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2.html):

  - [VK\_PIPELINE\_STAGE\_2\_TRANSFORM\_FEEDBACK\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html)

If [VK\_KHR\_acceleration\_structure](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_acceleration_structure.html) is supported:

- Extending [VkAccessFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2.html):

  - [VK\_ACCESS\_2\_ACCELERATION\_STRUCTURE\_READ\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html)
  - [VK\_ACCESS\_2\_ACCELERATION\_STRUCTURE\_WRITE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html)
- Extending [VkPipelineStageFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2.html):

  - [VK\_PIPELINE\_STAGE\_2\_ACCELERATION\_STRUCTURE\_BUILD\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html)

If [VK\_KHR\_fragment\_shading\_rate](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_fragment_shading_rate.html) is supported:

- Extending [VkAccessFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2.html):

  - [VK\_ACCESS\_2\_FRAGMENT\_SHADING\_RATE\_ATTACHMENT\_READ\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html)
- Extending [VkPipelineStageFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2.html):

  - [VK\_PIPELINE\_STAGE\_2\_FRAGMENT\_SHADING\_RATE\_ATTACHMENT\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html)

If [VK\_KHR\_ray\_tracing\_pipeline](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_ray_tracing_pipeline.html) is supported:

- Extending [VkPipelineStageFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2.html):

  - [VK\_PIPELINE\_STAGE\_2\_RAY\_TRACING\_SHADER\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html)

If [VK\_NV\_device\_generated\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_device_generated_commands.html) is supported:

- Extending [VkAccessFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2.html):

  - [VK\_ACCESS\_2\_COMMAND\_PREPROCESS\_READ\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html)
  - [VK\_ACCESS\_2\_COMMAND\_PREPROCESS\_WRITE\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html)
- Extending [VkPipelineStageFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2.html):

  - [VK\_PIPELINE\_STAGE\_2\_COMMAND\_PREPROCESS\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html)

If [VK\_NV\_mesh\_shader](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_mesh_shader.html) is supported:

- Extending [VkPipelineStageFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2.html):

  - [VK\_PIPELINE\_STAGE\_2\_MESH\_SHADER\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html)
  - [VK\_PIPELINE\_STAGE\_2\_TASK\_SHADER\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html)

If [VK\_NV\_ray\_tracing](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_ray_tracing.html) is supported:

- Extending [VkAccessFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2.html):

  - [VK\_ACCESS\_2\_ACCELERATION\_STRUCTURE\_READ\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html)
  - [VK\_ACCESS\_2\_ACCELERATION\_STRUCTURE\_WRITE\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html)
- Extending [VkPipelineStageFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2.html):

  - [VK\_PIPELINE\_STAGE\_2\_ACCELERATION\_STRUCTURE\_BUILD\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html)
  - [VK\_PIPELINE\_STAGE\_2\_RAY\_TRACING\_SHADER\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html)

If [VK\_NV\_shading\_rate\_image](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_shading_rate_image.html) is supported:

- Extending [VkAccessFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2.html):

  - [VK\_ACCESS\_2\_SHADING\_RATE\_IMAGE\_READ\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html)
- Extending [VkPipelineStageFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2.html):

  - [VK\_PIPELINE\_STAGE\_2\_SHADING\_RATE\_IMAGE\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html)

## Promotion to Vulkan 1.3

Vulkan APIs in this extension are included in core Vulkan 1.3, with the KHR suffix omitted. External interactions defined by this extension, such as SPIR-V token names, retain their original names. The original Vulkan API names are still available as aliases of the core functionality.

## Examples

See [https://github.com/KhronosGroup/Vulkan-Docs/wiki/Synchronization-Examples](https://github.com/KhronosGroup/Vulkan-Docs/wiki/Synchronization-Examples)
