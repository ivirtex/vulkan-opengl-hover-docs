[**VK_WHOLE_SIZE**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_WHOLE_SIZE.html) — Sentinel value to use entire remaining array length

[VK\_WHOLE\_SIZE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_WHOLE_SIZE.html) is a special value indicating that the entire remaining length of a buffer or allocation following a given `offset` should be used. It **can** be specified for [VkBufferMemoryBarrier](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferMemoryBarrier.html)::`size`, [vkMapMemory](https://docs.vulkan.org/refpages/latest/refpages/source/vkMapMemory.html)::`size`, and other similar structures.

```c
#define VK_WHOLE_SIZE (~0ULL)
```

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html)
