[**PFN_vkGetInstanceProcAddrLUNARG**](https://docs.vulkan.org/refpages/latest/refpages/source/PFN_vkGetInstanceProcAddrLUNARG.html) — Type definition for vkGetInstanceProcAddr

The type of [PFN\_vkGetInstanceProcAddrLUNARG](https://docs.vulkan.org/refpages/latest/refpages/source/PFN_vkGetInstanceProcAddrLUNARG.html) is:

```c
// Provided by VK_LUNARG_direct_driver_loading
typedef PFN_vkVoidFunction (*PFN_vkGetInstanceProcAddrLUNARG)(
    VkInstance instance,
    const char* pName);
```

## Parameters

- `instance` is a [VkInstance](https://docs.vulkan.org/refpages/latest/refpages/source/VkInstance.html) handle.
- `pName` is the name of a Vulkan command.

## Description

This type is compatible with the type of a pointer to the [vkGetInstanceProcAddr](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetInstanceProcAddr.html) command, but is used only to specify device driver addresses in [VkDirectDriverLoadingInfoLUNARG](https://docs.vulkan.org/refpages/latest/refpages/source/VkDirectDriverLoadingInfoLUNARG.html)::`pfnGetInstanceProcAddr`.

> This type exists only because of limitations in the XML schema and processing scripts, and its name may change in the future. Ideally we would use the `PFN_vkGetInstanceProcAddr` type generated in the `vulkan_core.h` header.

## See Also

[PFN\_vkVoidFunction](https://docs.vulkan.org/refpages/latest/refpages/source/PFN_vkVoidFunction.html), [VK\_LUNARG\_direct\_driver\_loading](https://docs.vulkan.org/refpages/latest/refpages/source/VK_LUNARG_direct_driver_loading.html), [VkDirectDriverLoadingInfoLUNARG](https://docs.vulkan.org/refpages/latest/refpages/source/VkDirectDriverLoadingInfoLUNARG.html), [VkInstance](https://docs.vulkan.org/refpages/latest/refpages/source/VkInstance.html)
