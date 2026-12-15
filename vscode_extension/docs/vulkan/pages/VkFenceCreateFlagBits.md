[**VkFenceCreateFlagBits**](https://docs.vulkan.org/refpages/latest/refpages/source/VkFenceCreateFlagBits.html) — Bitmask specifying initial state and behavior of a fence

```c
// Provided by VK_VERSION_1_0
typedef enum VkFenceCreateFlagBits {
    VK_FENCE_CREATE_SIGNALED_BIT = 0x00000001,
} VkFenceCreateFlagBits;
```

## Description

- [VK\_FENCE\_CREATE\_SIGNALED\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFenceCreateFlagBits.html) specifies that the fence object is created in the signaled state. Otherwise, it is created in the unsignaled state.

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkFenceCreateFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkFenceCreateFlags.html)
