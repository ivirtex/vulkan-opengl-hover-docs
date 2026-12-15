[**PFN_vkVoidFunction**](https://docs.vulkan.org/refpages/latest/refpages/source/PFN_vkVoidFunction.html) — Placeholder function pointer type returned by queries

The definition of [PFN\_vkVoidFunction](https://docs.vulkan.org/refpages/latest/refpages/source/PFN_vkVoidFunction.html) is:

```c
// Provided by VK_VERSION_1_0
typedef void (*PFN_vkVoidFunction)(void);
```

## Description

This type is returned from command function pointer queries, and **must** be cast to an actual command function pointer before use.

## See Also

[PFN\_vkGetInstanceProcAddrLUNARG](https://docs.vulkan.org/refpages/latest/refpages/source/PFN_vkGetInstanceProcAddrLUNARG.html), [VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [vkGetDeviceProcAddr](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceProcAddr.html), [vkGetInstanceProcAddr](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetInstanceProcAddr.html)
