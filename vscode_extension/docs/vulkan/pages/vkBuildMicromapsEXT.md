[**vkBuildMicromapsEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkBuildMicromapsEXT.html) — Build a micromap on the host

To build [VkMicromapEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapEXT.html) on the host, call:

> This functionality is superseded by [vkCmdBuildMicromapsEXT](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#vkCmdBuildMicromapsEXT). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-host-builds) for more information.

```c
// Provided by VK_EXT_opacity_micromap
VkResult vkBuildMicromapsEXT(
    VkDevice                                    device,
    VkDeferredOperationKHR                      deferredOperation,
    uint32_t                                    infoCount,
    const VkMicromapBuildInfoEXT*               pInfos);
```

## Parameters

- `device` is the `VkDevice` for which the micromaps are being built.
- `deferredOperation` is an optional [VkDeferredOperationKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeferredOperationKHR.html) to [request deferral](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#deferred-host-operations-requesting) for this command.
- `infoCount` is the number of micromaps to build. It specifies the number of the `pInfos` that **must** be provided.
- `pInfos` is a pointer to an array of `infoCount` [VkMicromapBuildInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapBuildInfoEXT.html) structures defining the geometry used to build each micromap.

## Description

This command fulfills the same task as [vkCmdBuildMicromapsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBuildMicromapsEXT.html) but is executed by the host.

The `vkBuildMicromapsEXT` command provides the ability to initiate multiple micromap builds, however there is no ordering or synchronization implied between any of the individual micromap builds.

> This means that there **cannot** be any memory aliasing between any micromap memories or scratch memories being used by any of the builds.

The input buffers passed to this command will be referenced by the implementation for the duration of the command. Micromaps **must** be fully self-contained. The application **can** reuse or free any memory which was used by the command as an input or as scratch without affecting the results of a subsequent acceleration structure build using the micromap or traversal of that acceleration structure.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/vkBuildMicromapsEXT.html#_description)

### Return Codes

On success, this command returns

`VK_OPERATION_DEFERRED_KHR`, `VK_OPERATION_NOT_DEFERRED_KHR`, `VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_EXT\_opacity\_micromap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_opacity_micromap.html), [VkDeferredOperationKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeferredOperationKHR.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkMicromapBuildInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapBuildInfoEXT.html)
