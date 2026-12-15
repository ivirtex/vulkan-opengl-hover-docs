[**VkResolveImageFlagBitsKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveImageFlagBitsKHR.html) — Bitmask specifying additional properties of a resolve image operation

Bits which **can** be set in [VkResolveImageModeInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveImageModeInfoKHR.html)::`flags`, describing additional properties of a resolve operation, are:

```c
// Provided by VK_KHR_maintenance10
typedef enum VkResolveImageFlagBitsKHR {
  // Provided by VK_KHR_maintenance10 with VK_VERSION_1_3 or VK_KHR_copy_commands2
    VK_RESOLVE_IMAGE_SKIP_TRANSFER_FUNCTION_BIT_KHR = 0x00000001,
  // Provided by VK_KHR_maintenance10 with VK_VERSION_1_3 or VK_KHR_copy_commands2
    VK_RESOLVE_IMAGE_ENABLE_TRANSFER_FUNCTION_BIT_KHR = 0x00000002,
} VkResolveImageFlagBitsKHR;
```

## Description

- [VK\_RESOLVE\_IMAGE\_SKIP\_TRANSFER\_FUNCTION\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveImageFlagBitsKHR.html) specifies that resolve operations happening to an sRGB encoded image **must** not convert samples from nonlinear to linear before averaging.
- [VK\_RESOLVE\_IMAGE\_ENABLE\_TRANSFER\_FUNCTION\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveImageFlagBitsKHR.html) specifies that resolve operations happening to an sRGB encoded image **must** convert samples from nonlinear to linear before averaging.

## See Also

[VK\_KHR\_maintenance10](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance10.html), [VkResolveImageFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveImageFlagsKHR.html)
