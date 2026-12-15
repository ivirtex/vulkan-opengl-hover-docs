[**VkDirectDriverLoadingModeLUNARG**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDirectDriverLoadingModeLUNARG.html) — Specify loader behavior of added drivers

Possible values of [VkDirectDriverLoadingListLUNARG](https://docs.vulkan.org/refpages/latest/refpages/source/VkDirectDriverLoadingListLUNARG.html)::`mode`, specifying the mode in which drivers are used, are:

```c
// Provided by VK_LUNARG_direct_driver_loading
typedef enum VkDirectDriverLoadingModeLUNARG {
    VK_DIRECT_DRIVER_LOADING_MODE_EXCLUSIVE_LUNARG = 0,
    VK_DIRECT_DRIVER_LOADING_MODE_INCLUSIVE_LUNARG = 1,
} VkDirectDriverLoadingModeLUNARG;
```

## Description

- [VK\_DIRECT\_DRIVER\_LOADING\_MODE\_EXCLUSIVE\_LUNARG](https://docs.vulkan.org/refpages/latest/refpages/source/VkDirectDriverLoadingModeLUNARG.html) specifies that the provided drivers are used instead of the system-loaded drivers.
- [VK\_DIRECT\_DRIVER\_LOADING\_MODE\_INCLUSIVE\_LUNARG](https://docs.vulkan.org/refpages/latest/refpages/source/VkDirectDriverLoadingModeLUNARG.html) specifies that the provided drivers are used in addition to the system-loaded drivers.

## See Also

[VK\_LUNARG\_direct\_driver\_loading](https://docs.vulkan.org/refpages/latest/refpages/source/VK_LUNARG_direct_driver_loading.html), [VkDirectDriverLoadingListLUNARG](https://docs.vulkan.org/refpages/latest/refpages/source/VkDirectDriverLoadingListLUNARG.html)
