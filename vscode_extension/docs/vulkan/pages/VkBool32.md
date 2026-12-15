[**VkBool32**](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html) — Vulkan boolean type

[VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html) represents boolean `True` and `False` values, since C does not have a sufficiently portable built-in boolean type:

```c
// Provided by VK_VERSION_1_0
typedef uint32_t VkBool32;
```

## Description

[VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html) represents a boolean **True** (unsigned integer 1) value, and [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html) a boolean **False** (unsigned integer 0) value.

All values returned from a Vulkan implementation in a [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html) will be either [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html) or [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html).

Applications **must** not pass any other values than [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html) or [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html) into a Vulkan implementation where a [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html) is expected.
