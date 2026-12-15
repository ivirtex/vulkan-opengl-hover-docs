[**VkAccessFlagBits3KHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits3KHR.html) — Access flags for VkAccessFlags3KHR

Bits which **can** be set in the `srcAccessMask3` and `dstAccessMask3` members of [VkMemoryBarrierAccessFlags3KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryBarrierAccessFlags3KHR.html), specifying access behavior, are:

```c
// Provided by VK_KHR_maintenance8
// Flag bits for VkAccessFlagBits3KHR
typedef VkFlags64 VkAccessFlagBits3KHR;
static const VkAccessFlagBits3KHR VK_ACCESS_3_NONE_KHR = 0ULL;
```

## Description

- [VK\_ACCESS\_3\_NONE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits3KHR.html) specifies no additional accesses.

## See Also

[VK\_KHR\_maintenance8](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance8.html), [VkAccessFlags3KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlags3KHR.html)
