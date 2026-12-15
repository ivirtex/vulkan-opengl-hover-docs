[**vkEndCommandBuffer**](https://docs.vulkan.org/refpages/latest/refpages/source/vkEndCommandBuffer.html) — Finish recording a command buffer

To complete recording of a command buffer, call:

```c
// Provided by VK_VERSION_1_0
VkResult vkEndCommandBuffer(
    VkCommandBuffer commandBuffer);
```

## Parameters

- `commandBuffer` is the command buffer to complete recording.

## Description

The command buffer **must** have been in the [recording state](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#commandbuffers-lifecycle), and, if successful, is moved to the [executable state](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#commandbuffers-lifecycle).

If there was an error during recording, the application will be notified by an unsuccessful return code returned by `vkEndCommandBuffer`, and the command buffer will be moved to the [invalid state](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#commandbuffers-lifecycle).

In case the application recorded one or more [video encode operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-encode-operations) into the command buffer, implementations **may** return the [VK\_ERROR\_INVALID\_VIDEO\_STD\_PARAMETERS\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) error if any of the specified Video Std parameters do not adhere to the syntactic or semantic requirements of the used video compression standard, or if values derived from parameters according to the rules defined by the used video compression standard do not adhere to the capabilities of the video compression standard or the implementation.

> Applications **should** not rely on the [VK\_ERROR\_INVALID\_VIDEO\_STD\_PARAMETERS\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) error being returned by any command as a means to verify Video Std parameters, as implementations are not required to report the error in any specific set of cases.

### Valid Usage

- `commandBuffer` **must** be in the [recording state](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#commandbuffers-lifecycle)
- If `commandBuffer` is a primary command buffer, there **must** not be an active render pass instance
- All queries made [active](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#queries-operation-active) during the recording of `commandBuffer` **must** have been made inactive
- Conditional rendering **must** not be [active](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#active-conditional-rendering)
- There **must** be no video session object bound
- If `commandBuffer` is a secondary command buffer, there **must** not be an outstanding [vkCmdBeginDebugUtilsLabelEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginDebugUtilsLabelEXT.html) command recorded to `commandBuffer` that has not previously been ended by a call to [vkCmdEndDebugUtilsLabelEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdEndDebugUtilsLabelEXT.html)
- If `commandBuffer` is a secondary command buffer, there **must** not be an outstanding [vkCmdDebugMarkerBeginEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDebugMarkerBeginEXT.html) command recorded to `commandBuffer` that has not previously been ended by a call to [vkCmdDebugMarkerEndEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDebugMarkerEndEXT.html)
- `commandBuffer` **must** not have any shader instrumentation [active](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-instrumentation-active)

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_INVALID_VIDEO_STD_PARAMETERS_KHR`, `VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html)
