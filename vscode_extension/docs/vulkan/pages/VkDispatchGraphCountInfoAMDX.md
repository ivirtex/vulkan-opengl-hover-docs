[**VkDispatchGraphCountInfoAMDX**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDispatchGraphCountInfoAMDX.html) — Structure specifying count parameters for execution graph dispatch

The `VkDispatchGraphCountInfoAMDX` structure is defined as:

```c
// Provided by VK_AMDX_shader_enqueue
typedef struct VkDispatchGraphCountInfoAMDX {
    uint32_t count;
    VkDeviceOrHostAddressConstAMDX infos;
    uint64_t stride;
} VkDispatchGraphCountInfoAMDX;
```

## Members

- `count` is the number of dispatches to perform.
- `infos` is the device or host address of a flat array of [VkDispatchGraphInfoAMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkDispatchGraphInfoAMDX.html) structures.
- `stride` is the byte stride between successive [VkDispatchGraphInfoAMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkDispatchGraphInfoAMDX.html) structures in `infos`.

## Description

Whether `infos` is consumed as a device or host pointer is defined by the command this structure is used in.

## See Also

[VK\_AMDX\_shader\_enqueue](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMDX_shader_enqueue.html), [VkDeviceOrHostAddressConstAMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceOrHostAddressConstAMDX.html), [vkCmdDispatchGraphAMDX](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDispatchGraphAMDX.html), [vkCmdDispatchGraphIndirectAMDX](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDispatchGraphIndirectAMDX.html), [vkCmdDispatchGraphIndirectCountAMDX](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDispatchGraphIndirectCountAMDX.html)
