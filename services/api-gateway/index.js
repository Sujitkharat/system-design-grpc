const express = require("express");
const grpc = require("@grpc/grpc-js");
const protoLoader = require("@grpc/proto-loader");

const app = express();
app.use(express.json());

function loadProto(path) {
    const packageDef = protoLoader.loadSync(path, {
        keepCase: true,
        longs: String,
        enums: String,
        defaults: true,
    });
    return grpc.loadPackageDefinition(packageDef);
}

const userProto = loadProto("./proto/user/v1/user.proto").user.v1;
const orderProto = loadProto("./proto/order/v1/order.proto").order.v1;

const userClient = new userProto.UserService(
    "user-service:50051",
    grpc.credentials.createInsecure()
);

const orderClient = new orderProto.OrderService(
    "order-service:50052",
    grpc.credentials.createInsecure()
);

// Create User
app.post("/users", (req, res) => {
    userClient.CreateUser(req.body, (err, response) => {
        if (err) return res.status(500).json({ error: err.message });
        res.json(response);
    });
});

// Create Order
app.post("/orders", (req, res) => {
    orderClient.CreateOrder(req.body, (err, response) => {
        if (err) return res.status(500).json({ error: err.message });
        res.json(response);
    });
});

// Get Order
app.get("/orders/:id", (req, res) => {
    orderClient.GetOrder({ order_id: req.params.id }, (err, response) => {
        if (err) return res.status(404).json({ error: err.message });
        res.json(response);
    });
});

app.listen(3000, () => {
    console.log("API Gateway running on port 3000");
});
