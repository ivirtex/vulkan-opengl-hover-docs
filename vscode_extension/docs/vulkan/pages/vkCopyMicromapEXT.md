[**vkCopyMicromapEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCopyMicromapEXT.html) — Copy a micromap on the host

To copy or compact a [VkMicromapEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapEXT.html) on the host, call:

> This functionality is superseded by [vkCmdCopyMicromapEXT](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#vkCmdCopyMicromapEXT). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-host-builds) for more information.

```c
// Provided by VK_EXT_opacity_micromap
VkResult vkCopyMicromapEXT(
    VkDevice                                    device,
    VkDeferredOperationKHR                      deferredOperation,
    const VkCopyMicromapInfoEXT*                pInfo);
```

## Parameters

- `device` is the device which owns the micromaps.
- `deferredOperation` is an optional [VkDeferredOperationKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeferredOperationKHR.html) to [request deferral](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#deferred-host-operations-requesting) for this command.
- `pInfo` is a pointer to a [VkCopyMicromapInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMicromapInfoEXT.html) structure defining the copy operation.

## Description

This command fulfills the same task as [vkCmdCopyMicromapEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyMicromapEXT.html) but is executed by the host.

### Valid Usage

- Any previous deferred operation that was associated with `deferredOperation` **must** be complete
- The `buffer` used to create `pInfo->src` **must** be bound to host-visible device memory
- The `buffer` used to create `pInfo->dst` **must** be bound to host-visible device memory
- The [`VkPhysicalDeviceOpacityMicromapFeaturesEXT`::`micromapHostCommands`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-micromapHostCommandsEXT) feature **must** be enabled
- The `buffer` used to create `pInfo->src` **must** be bound to memory that was not allocated with multiple instances
- The `buffer` used to create `pInfo->dst` **must** be bound to memory that was not allocated with multiple instances
- The source micromap `src` **must** have been constructed prior to the execution of this command

### Return Codes

On success, this command returns

`VK_OPERATION_DEFERRED_KHR`, `VK_OPERATION_NOT_DEFERRED_KHR`, `VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_EXT\_opacity\_micromap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_opacity_micromap.html), [VkCopyMicromapInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMicromapInfoEXT.html), [VkDeferredOperationKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeferredOperationKHR.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html)
