[**vkCopyMicromapToMemoryEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCopyMicromapToMemoryEXT.html) — Serialize a micromap on the host

To copy a [VkMicromapEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapEXT.html) to host accessible memory, call:

> This functionality is superseded by [vkCmdCopyMicromapToMemoryEXT](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#vkCmdCopyMicromapToMemoryEXT). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-host-builds) for more information.

```c
// Provided by VK_EXT_opacity_micromap
VkResult vkCopyMicromapToMemoryEXT(
    VkDevice                                    device,
    VkDeferredOperationKHR                      deferredOperation,
    const VkCopyMicromapToMemoryInfoEXT*        pInfo);
```

## Parameters

- `device` is the device which owns `pInfo->src`.
- `deferredOperation` is an optional [VkDeferredOperationKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeferredOperationKHR.html) to [request deferral](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#deferred-host-operations-requesting) for this command.
- `pInfo` is a pointer to a [VkCopyMicromapToMemoryInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMicromapToMemoryInfoEXT.html) structure defining the copy operation.

## Description

This command fulfills the same task as [vkCmdCopyMicromapToMemoryEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyMicromapToMemoryEXT.html) but is executed by the host.

This command produces the same results as [vkCmdCopyMicromapToMemoryEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyMicromapToMemoryEXT.html), but writes its result directly to a host pointer, and is executed on the host rather than the device. The output **may** not necessarily be bit-for-bit identical, but is compatible for use with either [vkCmdCopyMemoryToMicromapEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyMemoryToMicromapEXT.html) or [vkCopyMemoryToMicromapEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCopyMemoryToMicromapEXT.html).

### Valid Usage

- Any previous deferred operation that was associated with `deferredOperation` **must** be complete
- The `buffer` used to create `pInfo->src` **must** be bound to host-visible device memory
- `pInfo->dst.hostAddress` **must** be a valid host pointer
- `pInfo->dst.hostAddress` **must** be aligned to 16 bytes
- The [`VkPhysicalDeviceOpacityMicromapFeaturesEXT`::`micromapHostCommands`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-micromapHostCommandsEXT) feature **must** be enabled
- The `buffer` used to create `pInfo->src` **must** be bound to memory that was not allocated with multiple instances

### Return Codes

On success, this command returns

`VK_OPERATION_DEFERRED_KHR`, `VK_OPERATION_NOT_DEFERRED_KHR`, `VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_EXT\_opacity\_micromap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_opacity_micromap.html), [VkCopyMicromapToMemoryInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMicromapToMemoryInfoEXT.html), [VkDeferredOperationKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeferredOperationKHR.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html)
