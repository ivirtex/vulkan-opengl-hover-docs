[**MTLCommandQueue_id**](https://docs.vulkan.org/refpages/latest/refpages/source/MTLCommandQueue_id.html) — Metal MTLCommandQueue type reference

The type `id<MTLCommandQueue>` is defined in Apple’s Metal framework, but to remove an unnecessary compile time dependency, an incomplete type definition of [MTLCommandQueue\_id](https://docs.vulkan.org/refpages/latest/refpages/source/MTLCommandQueue_id.html) is provided in the Vulkan headers:

```c
// Provided by VK_EXT_metal_objects
#ifdef __OBJC__
@protocol MTLCommandQueue;
typedef __unsafe_unretained id<MTLCommandQueue> MTLCommandQueue_id;
#else
typedef void* MTLCommandQueue_id;
#endif
```

## See Also

[VK\_EXT\_metal\_objects](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_metal_objects.html)
