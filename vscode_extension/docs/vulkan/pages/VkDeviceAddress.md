[**VkDeviceAddress**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html) — Vulkan device address type

[VkDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html) represents device buffer address values:

```c
// Provided by VK_VERSION_1_0
typedef uint64_t VkDeviceAddress;
```

### Valid Usage

- A valid [VkDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html) **must** be equal to the sum of an address retrieved from a [VkBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuffer.html) via [vkGetBufferDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetBufferDeviceAddress.html), and any offset in the range \[0, `size`), where `size` is the value of [VkBufferCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCreateInfo.html)::`size` used to create that [VkBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuffer.html)
- If a [VkDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html) was retrieved from a non-sparse buffer, that buffer **must** be bound completely and contiguously to a single `VkDeviceMemory` object
